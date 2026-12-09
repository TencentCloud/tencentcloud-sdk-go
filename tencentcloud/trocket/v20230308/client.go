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

package v20230308

import (
    "context"
    "errors"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
)

const APIVersion = "2023-03-08"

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


func NewChangeMigratingTopicToNextStageRequest() (request *ChangeMigratingTopicToNextStageRequest) {
    request = &ChangeMigratingTopicToNextStageRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "ChangeMigratingTopicToNextStage")
    
    
    return
}

func NewChangeMigratingTopicToNextStageResponse() (response *ChangeMigratingTopicToNextStageResponse) {
    response = &ChangeMigratingTopicToNextStageResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ChangeMigratingTopicToNextStage
// 修改迁移中的Topic状态进入下一步
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
func (c *Client) ChangeMigratingTopicToNextStage(request *ChangeMigratingTopicToNextStageRequest) (response *ChangeMigratingTopicToNextStageResponse, err error) {
    return c.ChangeMigratingTopicToNextStageWithContext(context.Background(), request)
}

// ChangeMigratingTopicToNextStage
// 修改迁移中的Topic状态进入下一步
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
func (c *Client) ChangeMigratingTopicToNextStageWithContext(ctx context.Context, request *ChangeMigratingTopicToNextStageRequest) (response *ChangeMigratingTopicToNextStageResponse, err error) {
    if request == nil {
        request = NewChangeMigratingTopicToNextStageRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "ChangeMigratingTopicToNextStage")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ChangeMigratingTopicToNextStage require credential")
    }

    request.SetContext(ctx)
    
    response = NewChangeMigratingTopicToNextStageResponse()
    err = c.Send(request, response)
    return
}

func NewCreateConsumerGroupRequest() (request *CreateConsumerGroupRequest) {
    request = &CreateConsumerGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "CreateConsumerGroup")
    
    
    return
}

func NewCreateConsumerGroupResponse() (response *CreateConsumerGroupResponse) {
    response = &CreateConsumerGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateConsumerGroup
// 创建消费组。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的创建消费组接口文档见 [CreateRocketMQGroup](https://cloud.tencent.com/document/api/1179/63428)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_INSTANCENOTREADY = "FailedOperation.InstanceNotReady"
//  INVALIDPARAMETERVALUE_LITESUBPARAMNOTSUPPORTED = "InvalidParameterValue.LiteSubParamNotSupported"
//  INVALIDPARAMETERVALUE_LITESUBWILDCARDREQUIRESSHARED = "InvalidParameterValue.LiteSubWildcardRequiresShared"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  UNSUPPORTEDOPERATION_RESOURCEALREADYEXISTS = "UnsupportedOperation.ResourceAlreadyExists"
func (c *Client) CreateConsumerGroup(request *CreateConsumerGroupRequest) (response *CreateConsumerGroupResponse, err error) {
    return c.CreateConsumerGroupWithContext(context.Background(), request)
}

// CreateConsumerGroup
// 创建消费组。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的创建消费组接口文档见 [CreateRocketMQGroup](https://cloud.tencent.com/document/api/1179/63428)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_INSTANCENOTREADY = "FailedOperation.InstanceNotReady"
//  INVALIDPARAMETERVALUE_LITESUBPARAMNOTSUPPORTED = "InvalidParameterValue.LiteSubParamNotSupported"
//  INVALIDPARAMETERVALUE_LITESUBWILDCARDREQUIRESSHARED = "InvalidParameterValue.LiteSubWildcardRequiresShared"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  UNSUPPORTEDOPERATION_RESOURCEALREADYEXISTS = "UnsupportedOperation.ResourceAlreadyExists"
func (c *Client) CreateConsumerGroupWithContext(ctx context.Context, request *CreateConsumerGroupRequest) (response *CreateConsumerGroupResponse, err error) {
    if request == nil {
        request = NewCreateConsumerGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "CreateConsumerGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateConsumerGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateConsumerGroupResponse()
    err = c.Send(request, response)
    return
}

func NewCreateConsumerLabelRequest() (request *CreateConsumerLabelRequest) {
    request = &CreateConsumerLabelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "CreateConsumerLabel")
    
    
    return
}

func NewCreateConsumerLabelResponse() (response *CreateConsumerLabelResponse) {
    response = &CreateConsumerLabelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateConsumerLabel
// 创建消费组灰度标签
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_INSTANCENOTREADY = "FailedOperation.InstanceNotReady"
//  INVALIDPARAMETERVALUE_LITESUBPARAMNOTSUPPORTED = "InvalidParameterValue.LiteSubParamNotSupported"
//  INVALIDPARAMETERVALUE_LITESUBWILDCARDREQUIRESSHARED = "InvalidParameterValue.LiteSubWildcardRequiresShared"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  UNSUPPORTEDOPERATION_RESOURCEALREADYEXISTS = "UnsupportedOperation.ResourceAlreadyExists"
func (c *Client) CreateConsumerLabel(request *CreateConsumerLabelRequest) (response *CreateConsumerLabelResponse, err error) {
    return c.CreateConsumerLabelWithContext(context.Background(), request)
}

// CreateConsumerLabel
// 创建消费组灰度标签
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_INSTANCENOTREADY = "FailedOperation.InstanceNotReady"
//  INVALIDPARAMETERVALUE_LITESUBPARAMNOTSUPPORTED = "InvalidParameterValue.LiteSubParamNotSupported"
//  INVALIDPARAMETERVALUE_LITESUBWILDCARDREQUIRESSHARED = "InvalidParameterValue.LiteSubWildcardRequiresShared"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  UNSUPPORTEDOPERATION_RESOURCEALREADYEXISTS = "UnsupportedOperation.ResourceAlreadyExists"
func (c *Client) CreateConsumerLabelWithContext(ctx context.Context, request *CreateConsumerLabelRequest) (response *CreateConsumerLabelResponse, err error) {
    if request == nil {
        request = NewCreateConsumerLabelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "CreateConsumerLabel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateConsumerLabel require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateConsumerLabelResponse()
    err = c.Send(request, response)
    return
}

func NewCreateConsumerLabelsRequest() (request *CreateConsumerLabelsRequest) {
    request = &CreateConsumerLabelsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "CreateConsumerLabels")
    
    
    return
}

func NewCreateConsumerLabelsResponse() (response *CreateConsumerLabelsResponse) {
    response = &CreateConsumerLabelsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateConsumerLabels
// 批量创建消费组灰度标签
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateConsumerLabels(request *CreateConsumerLabelsRequest) (response *CreateConsumerLabelsResponse, err error) {
    return c.CreateConsumerLabelsWithContext(context.Background(), request)
}

// CreateConsumerLabels
// 批量创建消费组灰度标签
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateConsumerLabelsWithContext(ctx context.Context, request *CreateConsumerLabelsRequest) (response *CreateConsumerLabelsResponse, err error) {
    if request == nil {
        request = NewCreateConsumerLabelsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "CreateConsumerLabels")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateConsumerLabels require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateConsumerLabelsResponse()
    err = c.Send(request, response)
    return
}

func NewCreateInstanceRequest() (request *CreateInstanceRequest) {
    request = &CreateInstanceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "CreateInstance")
    
    
    return
}

func NewCreateInstanceResponse() (response *CreateInstanceResponse) {
    response = &CreateInstanceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateInstance
// 创建 RocketMQ 5.x 集群。
//
// 当前 API 适用集群：5.x 集群。创建 4.x 专享/通用集群的接口文档见 [CreateRocketMQVipInstance](https://cloud.tencent.com/document/product/1179/95721)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateInstance(request *CreateInstanceRequest) (response *CreateInstanceResponse, err error) {
    return c.CreateInstanceWithContext(context.Background(), request)
}

// CreateInstance
// 创建 RocketMQ 5.x 集群。
//
// 当前 API 适用集群：5.x 集群。创建 4.x 专享/通用集群的接口文档见 [CreateRocketMQVipInstance](https://cloud.tencent.com/document/product/1179/95721)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateInstanceWithContext(ctx context.Context, request *CreateInstanceRequest) (response *CreateInstanceResponse, err error) {
    if request == nil {
        request = NewCreateInstanceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "CreateInstance")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateInstance require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateInstanceResponse()
    err = c.Send(request, response)
    return
}

func NewCreateMigrationTaskRequest() (request *CreateMigrationTaskRequest) {
    request = &CreateMigrationTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "CreateMigrationTask")
    
    
    return
}

func NewCreateMigrationTaskResponse() (response *CreateMigrationTaskResponse) {
    response = &CreateMigrationTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateMigrationTask
// 创建元数据迁移上云任务
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateMigrationTask(request *CreateMigrationTaskRequest) (response *CreateMigrationTaskResponse, err error) {
    return c.CreateMigrationTaskWithContext(context.Background(), request)
}

// CreateMigrationTask
// 创建元数据迁移上云任务
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) CreateMigrationTaskWithContext(ctx context.Context, request *CreateMigrationTaskRequest) (response *CreateMigrationTaskResponse, err error) {
    if request == nil {
        request = NewCreateMigrationTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "CreateMigrationTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateMigrationTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateMigrationTaskResponse()
    err = c.Send(request, response)
    return
}

func NewCreateRoleRequest() (request *CreateRoleRequest) {
    request = &CreateRoleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "CreateRole")
    
    
    return
}

func NewCreateRoleResponse() (response *CreateRoleResponse) {
    response = &CreateRoleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateRole
// 添加角色。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的创建角色接口文档见 [CreateRocketMQRole](https://cloud.tencent.com/document/product/1179/107538)，给角色授权接口文档见 [CreateRocketMQEnvironmentRole](https://cloud.tencent.com/document/product/1179/107539)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_INSTANCENOTREADY = "FailedOperation.InstanceNotReady"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  UNSUPPORTEDOPERATION_RESOURCEALREADYEXISTS = "UnsupportedOperation.ResourceAlreadyExists"
func (c *Client) CreateRole(request *CreateRoleRequest) (response *CreateRoleResponse, err error) {
    return c.CreateRoleWithContext(context.Background(), request)
}

// CreateRole
// 添加角色。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的创建角色接口文档见 [CreateRocketMQRole](https://cloud.tencent.com/document/product/1179/107538)，给角色授权接口文档见 [CreateRocketMQEnvironmentRole](https://cloud.tencent.com/document/product/1179/107539)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_INSTANCENOTREADY = "FailedOperation.InstanceNotReady"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  UNSUPPORTEDOPERATION_RESOURCEALREADYEXISTS = "UnsupportedOperation.ResourceAlreadyExists"
func (c *Client) CreateRoleWithContext(ctx context.Context, request *CreateRoleRequest) (response *CreateRoleResponse, err error) {
    if request == nil {
        request = NewCreateRoleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "CreateRole")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateRole require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateRoleResponse()
    err = c.Send(request, response)
    return
}

func NewCreateTopicRequest() (request *CreateTopicRequest) {
    request = &CreateTopicRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "CreateTopic")
    
    
    return
}

func NewCreateTopicResponse() (response *CreateTopicResponse) {
    response = &CreateTopicResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// CreateTopic
// 创建 RocketMQ 主题。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的创建主题接口文档见 [CreateRocketMQTopic](https://cloud.tencent.com/document/api/1179/63426)
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_INSTANCENOTREADY = "FailedOperation.InstanceNotReady"
//  LIMITEXCEEDED_TOPICNUM = "LimitExceeded.TopicNum"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  UNSUPPORTEDOPERATION_RESOURCEALREADYEXISTS = "UnsupportedOperation.ResourceAlreadyExists"
func (c *Client) CreateTopic(request *CreateTopicRequest) (response *CreateTopicResponse, err error) {
    return c.CreateTopicWithContext(context.Background(), request)
}

// CreateTopic
// 创建 RocketMQ 主题。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的创建主题接口文档见 [CreateRocketMQTopic](https://cloud.tencent.com/document/api/1179/63426)
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_INSTANCENOTREADY = "FailedOperation.InstanceNotReady"
//  LIMITEXCEEDED_TOPICNUM = "LimitExceeded.TopicNum"
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  UNSUPPORTEDOPERATION_RESOURCEALREADYEXISTS = "UnsupportedOperation.ResourceAlreadyExists"
func (c *Client) CreateTopicWithContext(ctx context.Context, request *CreateTopicRequest) (response *CreateTopicResponse, err error) {
    if request == nil {
        request = NewCreateTopicRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "CreateTopic")
    
    if c.GetCredential() == nil {
        return nil, errors.New("CreateTopic require credential")
    }

    request.SetContext(ctx)
    
    response = NewCreateTopicResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteConsumerGroupRequest() (request *DeleteConsumerGroupRequest) {
    request = &DeleteConsumerGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DeleteConsumerGroup")
    
    
    return
}

func NewDeleteConsumerGroupResponse() (response *DeleteConsumerGroupResponse) {
    response = &DeleteConsumerGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteConsumerGroup
// 删除消费组。消费者组删除后，消费者组的所有配置和相关数据都会被清空，且无法找回。删除后，在线的消费者客户端会出现报错，建议您提前下线客户端。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的删除消费组接口文档见 [DeleteRocketMQGroup](https://cloud.tencent.com/document/api/1179/63424)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCENOTFOUND_GROUP = "ResourceNotFound.Group"
func (c *Client) DeleteConsumerGroup(request *DeleteConsumerGroupRequest) (response *DeleteConsumerGroupResponse, err error) {
    return c.DeleteConsumerGroupWithContext(context.Background(), request)
}

// DeleteConsumerGroup
// 删除消费组。消费者组删除后，消费者组的所有配置和相关数据都会被清空，且无法找回。删除后，在线的消费者客户端会出现报错，建议您提前下线客户端。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的删除消费组接口文档见 [DeleteRocketMQGroup](https://cloud.tencent.com/document/api/1179/63424)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCENOTFOUND_GROUP = "ResourceNotFound.Group"
func (c *Client) DeleteConsumerGroupWithContext(ctx context.Context, request *DeleteConsumerGroupRequest) (response *DeleteConsumerGroupResponse, err error) {
    if request == nil {
        request = NewDeleteConsumerGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DeleteConsumerGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteConsumerGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteConsumerGroupResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteConsumerLabelRequest() (request *DeleteConsumerLabelRequest) {
    request = &DeleteConsumerLabelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DeleteConsumerLabel")
    
    
    return
}

func NewDeleteConsumerLabelResponse() (response *DeleteConsumerLabelResponse) {
    response = &DeleteConsumerLabelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteConsumerLabel
// 删除消费组灰度标签
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCENOTFOUND_GROUP = "ResourceNotFound.Group"
func (c *Client) DeleteConsumerLabel(request *DeleteConsumerLabelRequest) (response *DeleteConsumerLabelResponse, err error) {
    return c.DeleteConsumerLabelWithContext(context.Background(), request)
}

// DeleteConsumerLabel
// 删除消费组灰度标签
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCENOTFOUND_GROUP = "ResourceNotFound.Group"
func (c *Client) DeleteConsumerLabelWithContext(ctx context.Context, request *DeleteConsumerLabelRequest) (response *DeleteConsumerLabelResponse, err error) {
    if request == nil {
        request = NewDeleteConsumerLabelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DeleteConsumerLabel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteConsumerLabel require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteConsumerLabelResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteConsumerLabelsRequest() (request *DeleteConsumerLabelsRequest) {
    request = &DeleteConsumerLabelsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DeleteConsumerLabels")
    
    
    return
}

func NewDeleteConsumerLabelsResponse() (response *DeleteConsumerLabelsResponse) {
    response = &DeleteConsumerLabelsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteConsumerLabels
// 批量删除消费组灰度标签
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteConsumerLabels(request *DeleteConsumerLabelsRequest) (response *DeleteConsumerLabelsResponse, err error) {
    return c.DeleteConsumerLabelsWithContext(context.Background(), request)
}

// DeleteConsumerLabels
// 批量删除消费组灰度标签
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteConsumerLabelsWithContext(ctx context.Context, request *DeleteConsumerLabelsRequest) (response *DeleteConsumerLabelsResponse, err error) {
    if request == nil {
        request = NewDeleteConsumerLabelsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DeleteConsumerLabels")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteConsumerLabels require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteConsumerLabelsResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteConsumerRouteConfigRequest() (request *DeleteConsumerRouteConfigRequest) {
    request = &DeleteConsumerRouteConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DeleteConsumerRouteConfig")
    
    
    return
}

func NewDeleteConsumerRouteConfigResponse() (response *DeleteConsumerRouteConfigResponse) {
    response = &DeleteConsumerRouteConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteConsumerRouteConfig
// 删除消费组灰度路由配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteConsumerRouteConfig(request *DeleteConsumerRouteConfigRequest) (response *DeleteConsumerRouteConfigResponse, err error) {
    return c.DeleteConsumerRouteConfigWithContext(context.Background(), request)
}

// DeleteConsumerRouteConfig
// 删除消费组灰度路由配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteConsumerRouteConfigWithContext(ctx context.Context, request *DeleteConsumerRouteConfigRequest) (response *DeleteConsumerRouteConfigResponse, err error) {
    if request == nil {
        request = NewDeleteConsumerRouteConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DeleteConsumerRouteConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteConsumerRouteConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteConsumerRouteConfigResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteConsumerRouteConfigsRequest() (request *DeleteConsumerRouteConfigsRequest) {
    request = &DeleteConsumerRouteConfigsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DeleteConsumerRouteConfigs")
    
    
    return
}

func NewDeleteConsumerRouteConfigsResponse() (response *DeleteConsumerRouteConfigsResponse) {
    response = &DeleteConsumerRouteConfigsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteConsumerRouteConfigs
// 批量删除消费组灰度路由配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteConsumerRouteConfigs(request *DeleteConsumerRouteConfigsRequest) (response *DeleteConsumerRouteConfigsResponse, err error) {
    return c.DeleteConsumerRouteConfigsWithContext(context.Background(), request)
}

// DeleteConsumerRouteConfigs
// 批量删除消费组灰度路由配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DeleteConsumerRouteConfigsWithContext(ctx context.Context, request *DeleteConsumerRouteConfigsRequest) (response *DeleteConsumerRouteConfigsResponse, err error) {
    if request == nil {
        request = NewDeleteConsumerRouteConfigsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DeleteConsumerRouteConfigs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteConsumerRouteConfigs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteConsumerRouteConfigsResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteInstanceRequest() (request *DeleteInstanceRequest) {
    request = &DeleteInstanceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DeleteInstance")
    
    
    return
}

func NewDeleteInstanceResponse() (response *DeleteInstanceResponse) {
    response = &DeleteInstanceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteInstance
// 删除 RocketMQ 5.x 集群，删除前请先删除正在使用的主题、消费组和角色信息。
//
// 当前 API 适用集群：5.x 集群。删除 4.x 集群接口文档见 [DeleteRocketMQVipInstance](https://cloud.tencent.com/document/product/1179/95802)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DeleteInstance(request *DeleteInstanceRequest) (response *DeleteInstanceResponse, err error) {
    return c.DeleteInstanceWithContext(context.Background(), request)
}

// DeleteInstance
// 删除 RocketMQ 5.x 集群，删除前请先删除正在使用的主题、消费组和角色信息。
//
// 当前 API 适用集群：5.x 集群。删除 4.x 集群接口文档见 [DeleteRocketMQVipInstance](https://cloud.tencent.com/document/product/1179/95802)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCEINUSE = "ResourceInUse"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DeleteInstanceWithContext(ctx context.Context, request *DeleteInstanceRequest) (response *DeleteInstanceResponse, err error) {
    if request == nil {
        request = NewDeleteInstanceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DeleteInstance")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteInstance require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteInstanceResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteRoleRequest() (request *DeleteRoleRequest) {
    request = &DeleteRoleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DeleteRole")
    
    
    return
}

func NewDeleteRoleResponse() (response *DeleteRoleResponse) {
    response = &DeleteRoleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteRole
// 删除角色。请确保该角色相关信息不在当前代码中被使用。删除角色后，原先使用该角色进行生产或消费消息的密钥（AccessKey 和 SecretKey）将立即失效。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的删除角色接口文档见 [DeleteRocketMQRoles](https://cloud.tencent.com/document/product/1179/107536)，删除角色授权接口文档见 [DeleteRocketMQEnvironmentRoles](https://cloud.tencent.com/document/product/1179/107537)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_ROLE = "ResourceNotFound.Role"
func (c *Client) DeleteRole(request *DeleteRoleRequest) (response *DeleteRoleResponse, err error) {
    return c.DeleteRoleWithContext(context.Background(), request)
}

// DeleteRole
// 删除角色。请确保该角色相关信息不在当前代码中被使用。删除角色后，原先使用该角色进行生产或消费消息的密钥（AccessKey 和 SecretKey）将立即失效。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的删除角色接口文档见 [DeleteRocketMQRoles](https://cloud.tencent.com/document/product/1179/107536)，删除角色授权接口文档见 [DeleteRocketMQEnvironmentRoles](https://cloud.tencent.com/document/product/1179/107537)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_ROLE = "ResourceNotFound.Role"
func (c *Client) DeleteRoleWithContext(ctx context.Context, request *DeleteRoleRequest) (response *DeleteRoleResponse, err error) {
    if request == nil {
        request = NewDeleteRoleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DeleteRole")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteRole require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteRoleResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteSmoothMigrationTaskRequest() (request *DeleteSmoothMigrationTaskRequest) {
    request = &DeleteSmoothMigrationTaskRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DeleteSmoothMigrationTask")
    
    
    return
}

func NewDeleteSmoothMigrationTaskResponse() (response *DeleteSmoothMigrationTaskResponse) {
    response = &DeleteSmoothMigrationTaskResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteSmoothMigrationTask
// 删除平滑迁移任务，只有被取消的任务才可删除
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_ROLE = "ResourceNotFound.Role"
func (c *Client) DeleteSmoothMigrationTask(request *DeleteSmoothMigrationTaskRequest) (response *DeleteSmoothMigrationTaskResponse, err error) {
    return c.DeleteSmoothMigrationTaskWithContext(context.Background(), request)
}

// DeleteSmoothMigrationTask
// 删除平滑迁移任务，只有被取消的任务才可删除
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_ROLE = "ResourceNotFound.Role"
func (c *Client) DeleteSmoothMigrationTaskWithContext(ctx context.Context, request *DeleteSmoothMigrationTaskRequest) (response *DeleteSmoothMigrationTaskResponse, err error) {
    if request == nil {
        request = NewDeleteSmoothMigrationTaskRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DeleteSmoothMigrationTask")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteSmoothMigrationTask require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteSmoothMigrationTaskResponse()
    err = c.Send(request, response)
    return
}

func NewDeleteTopicRequest() (request *DeleteTopicRequest) {
    request = &DeleteTopicRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DeleteTopic")
    
    
    return
}

func NewDeleteTopicResponse() (response *DeleteTopicResponse) {
    response = &DeleteTopicResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DeleteTopic
// 删除主题。主题删除后，主题的所有配置和相关数据都会被清空，且无法找回。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的删除主题接口文档见 [DeleteRocketMQTopic](https://cloud.tencent.com/document/api/1179/63423)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
func (c *Client) DeleteTopic(request *DeleteTopicRequest) (response *DeleteTopicResponse, err error) {
    return c.DeleteTopicWithContext(context.Background(), request)
}

// DeleteTopic
// 删除主题。主题删除后，主题的所有配置和相关数据都会被清空，且无法找回。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的删除主题接口文档见 [DeleteRocketMQTopic](https://cloud.tencent.com/document/api/1179/63423)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
func (c *Client) DeleteTopicWithContext(ctx context.Context, request *DeleteTopicRequest) (response *DeleteTopicResponse, err error) {
    if request == nil {
        request = NewDeleteTopicRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DeleteTopic")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DeleteTopic require credential")
    }

    request.SetContext(ctx)
    
    response = NewDeleteTopicResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeConsumerClientRequest() (request *DescribeConsumerClientRequest) {
    request = &DescribeConsumerClientRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeConsumerClient")
    
    
    return
}

func NewDescribeConsumerClientResponse() (response *DescribeConsumerClientResponse) {
    response = &DescribeConsumerClientResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeConsumerClient
// 查询消费者客户端详情。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询消费者客户端详情接口文档见 [DescribeRocketMQConsumerConnectionDetail](https://cloud.tencent.com/document/product/1179/102490)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerClient(request *DescribeConsumerClientRequest) (response *DescribeConsumerClientResponse, err error) {
    return c.DescribeConsumerClientWithContext(context.Background(), request)
}

// DescribeConsumerClient
// 查询消费者客户端详情。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询消费者客户端详情接口文档见 [DescribeRocketMQConsumerConnectionDetail](https://cloud.tencent.com/document/product/1179/102490)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerClientWithContext(ctx context.Context, request *DescribeConsumerClientRequest) (response *DescribeConsumerClientResponse, err error) {
    if request == nil {
        request = NewDescribeConsumerClientRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeConsumerClient")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeConsumerClient require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeConsumerClientResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeConsumerClientListRequest() (request *DescribeConsumerClientListRequest) {
    request = &DescribeConsumerClientListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeConsumerClientList")
    
    
    return
}

func NewDescribeConsumerClientListResponse() (response *DescribeConsumerClientListResponse) {
    response = &DescribeConsumerClientListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeConsumerClientList
// 查询消费组下的客户端连接列表。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询消费组下的客户端列表接口文档见 [DescribeRocketMQConsumerConnections](https://cloud.tencent.com/document/product/1179/100460)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerClientList(request *DescribeConsumerClientListRequest) (response *DescribeConsumerClientListResponse, err error) {
    return c.DescribeConsumerClientListWithContext(context.Background(), request)
}

// DescribeConsumerClientList
// 查询消费组下的客户端连接列表。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询消费组下的客户端列表接口文档见 [DescribeRocketMQConsumerConnections](https://cloud.tencent.com/document/product/1179/100460)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerClientListWithContext(ctx context.Context, request *DescribeConsumerClientListRequest) (response *DescribeConsumerClientListResponse, err error) {
    if request == nil {
        request = NewDescribeConsumerClientListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeConsumerClientList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeConsumerClientList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeConsumerClientListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeConsumerGroupRequest() (request *DescribeConsumerGroupRequest) {
    request = &DescribeConsumerGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeConsumerGroup")
    
    
    return
}

func NewDescribeConsumerGroupResponse() (response *DescribeConsumerGroupResponse) {
    response = &DescribeConsumerGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeConsumerGroup
// 查询消费组详情。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询消费组详情接口文档见 [DescribeRocketMQConsumerConnections](https://cloud.tencent.com/document/product/1179/100460)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_GROUP = "ResourceNotFound.Group"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerGroup(request *DescribeConsumerGroupRequest) (response *DescribeConsumerGroupResponse, err error) {
    return c.DescribeConsumerGroupWithContext(context.Background(), request)
}

// DescribeConsumerGroup
// 查询消费组详情。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询消费组详情接口文档见 [DescribeRocketMQConsumerConnections](https://cloud.tencent.com/document/product/1179/100460)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_GROUP = "ResourceNotFound.Group"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerGroupWithContext(ctx context.Context, request *DescribeConsumerGroupRequest) (response *DescribeConsumerGroupResponse, err error) {
    if request == nil {
        request = NewDescribeConsumerGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeConsumerGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeConsumerGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeConsumerGroupResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeConsumerGroupListRequest() (request *DescribeConsumerGroupListRequest) {
    request = &DescribeConsumerGroupListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeConsumerGroupList")
    
    
    return
}

func NewDescribeConsumerGroupListResponse() (response *DescribeConsumerGroupListResponse) {
    response = &DescribeConsumerGroupListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeConsumerGroupList
// 获取消费组列表，Filter参数使用说明如下：
//
// 
//
// - ConsumerGroupName 消费组名称，支持模糊查询，从 [DescribeConsumerGroupList](https://cloud.tencent.com/document/api/1493/101535) 接口返回的 [ConsumeGroupItem](https://cloud.tencent.com/document/api/1493/96031#ConsumeGroupItem) 或控制台获得。
//
// - ConsumeMessageOrderly，投递顺序性，枚举值如下：
//
//     - true 顺序投递
//
//     - false 并发投递
//
// - RetryPolicy，重试策略，枚举值如下：
//
//     - EXPONENTIAL：固定间隔
//
//     - CUSTOMIZED：阶梯退避
//
// 
//
// Filters示例： 
//
// [{ "Name": "ConsumeMessageOrderly", "Values": ["true"] }]
//
// 当前 API 适用集群：5.x 集群。4.x 集群的获取消费组列表接口文档见 [DescribeRocketMQGroups](https://cloud.tencent.com/document/api/1179/63420)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerGroupList(request *DescribeConsumerGroupListRequest) (response *DescribeConsumerGroupListResponse, err error) {
    return c.DescribeConsumerGroupListWithContext(context.Background(), request)
}

// DescribeConsumerGroupList
// 获取消费组列表，Filter参数使用说明如下：
//
// 
//
// - ConsumerGroupName 消费组名称，支持模糊查询，从 [DescribeConsumerGroupList](https://cloud.tencent.com/document/api/1493/101535) 接口返回的 [ConsumeGroupItem](https://cloud.tencent.com/document/api/1493/96031#ConsumeGroupItem) 或控制台获得。
//
// - ConsumeMessageOrderly，投递顺序性，枚举值如下：
//
//     - true 顺序投递
//
//     - false 并发投递
//
// - RetryPolicy，重试策略，枚举值如下：
//
//     - EXPONENTIAL：固定间隔
//
//     - CUSTOMIZED：阶梯退避
//
// 
//
// Filters示例： 
//
// [{ "Name": "ConsumeMessageOrderly", "Values": ["true"] }]
//
// 当前 API 适用集群：5.x 集群。4.x 集群的获取消费组列表接口文档见 [DescribeRocketMQGroups](https://cloud.tencent.com/document/api/1179/63420)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerGroupListWithContext(ctx context.Context, request *DescribeConsumerGroupListRequest) (response *DescribeConsumerGroupListResponse, err error) {
    if request == nil {
        request = NewDescribeConsumerGroupListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeConsumerGroupList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeConsumerGroupList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeConsumerGroupListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeConsumerLabelRequest() (request *DescribeConsumerLabelRequest) {
    request = &DescribeConsumerLabelRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeConsumerLabel")
    
    
    return
}

func NewDescribeConsumerLabelResponse() (response *DescribeConsumerLabelResponse) {
    response = &DescribeConsumerLabelResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeConsumerLabel
// 查询消费组某个灰度标签详情
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerLabel(request *DescribeConsumerLabelRequest) (response *DescribeConsumerLabelResponse, err error) {
    return c.DescribeConsumerLabelWithContext(context.Background(), request)
}

// DescribeConsumerLabel
// 查询消费组某个灰度标签详情
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerLabelWithContext(ctx context.Context, request *DescribeConsumerLabelRequest) (response *DescribeConsumerLabelResponse, err error) {
    if request == nil {
        request = NewDescribeConsumerLabelRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeConsumerLabel")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeConsumerLabel require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeConsumerLabelResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeConsumerLabelListRequest() (request *DescribeConsumerLabelListRequest) {
    request = &DescribeConsumerLabelListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeConsumerLabelList")
    
    
    return
}

func NewDescribeConsumerLabelListResponse() (response *DescribeConsumerLabelListResponse) {
    response = &DescribeConsumerLabelListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeConsumerLabelList
// 查询消费组下灰度标签列表
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerLabelList(request *DescribeConsumerLabelListRequest) (response *DescribeConsumerLabelListResponse, err error) {
    return c.DescribeConsumerLabelListWithContext(context.Background(), request)
}

// DescribeConsumerLabelList
// 查询消费组下灰度标签列表
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerLabelListWithContext(ctx context.Context, request *DescribeConsumerLabelListRequest) (response *DescribeConsumerLabelListResponse, err error) {
    if request == nil {
        request = NewDescribeConsumerLabelListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeConsumerLabelList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeConsumerLabelList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeConsumerLabelListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeConsumerLabelListsRequest() (request *DescribeConsumerLabelListsRequest) {
    request = &DescribeConsumerLabelListsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeConsumerLabelLists")
    
    
    return
}

func NewDescribeConsumerLabelListsResponse() (response *DescribeConsumerLabelListsResponse) {
    response = &DescribeConsumerLabelListsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeConsumerLabelLists
// 批量查询多个消费组的灰度标签列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeConsumerLabelLists(request *DescribeConsumerLabelListsRequest) (response *DescribeConsumerLabelListsResponse, err error) {
    return c.DescribeConsumerLabelListsWithContext(context.Background(), request)
}

// DescribeConsumerLabelLists
// 批量查询多个消费组的灰度标签列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeConsumerLabelListsWithContext(ctx context.Context, request *DescribeConsumerLabelListsRequest) (response *DescribeConsumerLabelListsResponse, err error) {
    if request == nil {
        request = NewDescribeConsumerLabelListsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeConsumerLabelLists")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeConsumerLabelLists require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeConsumerLabelListsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeConsumerLabelRoutesRequest() (request *DescribeConsumerLabelRoutesRequest) {
    request = &DescribeConsumerLabelRoutesRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeConsumerLabelRoutes")
    
    
    return
}

func NewDescribeConsumerLabelRoutesResponse() (response *DescribeConsumerLabelRoutesResponse) {
    response = &DescribeConsumerLabelRoutesResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeConsumerLabelRoutes
// 批量查询消费组灰度标签命中的 Topic 路由
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeConsumerLabelRoutes(request *DescribeConsumerLabelRoutesRequest) (response *DescribeConsumerLabelRoutesResponse, err error) {
    return c.DescribeConsumerLabelRoutesWithContext(context.Background(), request)
}

// DescribeConsumerLabelRoutes
// 批量查询消费组灰度标签命中的 Topic 路由
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeConsumerLabelRoutesWithContext(ctx context.Context, request *DescribeConsumerLabelRoutesRequest) (response *DescribeConsumerLabelRoutesResponse, err error) {
    if request == nil {
        request = NewDescribeConsumerLabelRoutesRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeConsumerLabelRoutes")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeConsumerLabelRoutes require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeConsumerLabelRoutesResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeConsumerLagRequest() (request *DescribeConsumerLagRequest) {
    request = &DescribeConsumerLagRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeConsumerLag")
    
    
    return
}

func NewDescribeConsumerLagResponse() (response *DescribeConsumerLagResponse) {
    response = &DescribeConsumerLagResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeConsumerLag
// 查询指定消费组堆积数。
//
// 当前 API 适用集群：4.x 集群和 5.x 集群。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerLag(request *DescribeConsumerLagRequest) (response *DescribeConsumerLagResponse, err error) {
    return c.DescribeConsumerLagWithContext(context.Background(), request)
}

// DescribeConsumerLag
// 查询指定消费组堆积数。
//
// 当前 API 适用集群：4.x 集群和 5.x 集群。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerLagWithContext(ctx context.Context, request *DescribeConsumerLagRequest) (response *DescribeConsumerLagResponse, err error) {
    if request == nil {
        request = NewDescribeConsumerLagRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeConsumerLag")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeConsumerLag require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeConsumerLagResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeConsumerRouteConfigRequest() (request *DescribeConsumerRouteConfigRequest) {
    request = &DescribeConsumerRouteConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeConsumerRouteConfig")
    
    
    return
}

func NewDescribeConsumerRouteConfigResponse() (response *DescribeConsumerRouteConfigResponse) {
    response = &DescribeConsumerRouteConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeConsumerRouteConfig
// 查询消费组当前生效的灰度路由配置
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerRouteConfig(request *DescribeConsumerRouteConfigRequest) (response *DescribeConsumerRouteConfigResponse, err error) {
    return c.DescribeConsumerRouteConfigWithContext(context.Background(), request)
}

// DescribeConsumerRouteConfig
// 查询消费组当前生效的灰度路由配置
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeConsumerRouteConfigWithContext(ctx context.Context, request *DescribeConsumerRouteConfigRequest) (response *DescribeConsumerRouteConfigResponse, err error) {
    if request == nil {
        request = NewDescribeConsumerRouteConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeConsumerRouteConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeConsumerRouteConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeConsumerRouteConfigResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeConsumerRouteConfigsRequest() (request *DescribeConsumerRouteConfigsRequest) {
    request = &DescribeConsumerRouteConfigsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeConsumerRouteConfigs")
    
    
    return
}

func NewDescribeConsumerRouteConfigsResponse() (response *DescribeConsumerRouteConfigsResponse) {
    response = &DescribeConsumerRouteConfigsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeConsumerRouteConfigs
// 批量查询消费组灰度路由配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeConsumerRouteConfigs(request *DescribeConsumerRouteConfigsRequest) (response *DescribeConsumerRouteConfigsResponse, err error) {
    return c.DescribeConsumerRouteConfigsWithContext(context.Background(), request)
}

// DescribeConsumerRouteConfigs
// 批量查询消费组灰度路由配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeConsumerRouteConfigsWithContext(ctx context.Context, request *DescribeConsumerRouteConfigsRequest) (response *DescribeConsumerRouteConfigsResponse, err error) {
    if request == nil {
        request = NewDescribeConsumerRouteConfigsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeConsumerRouteConfigs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeConsumerRouteConfigs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeConsumerRouteConfigsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeConsumerRouteVersionListRequest() (request *DescribeConsumerRouteVersionListRequest) {
    request = &DescribeConsumerRouteVersionListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeConsumerRouteVersionList")
    
    
    return
}

func NewDescribeConsumerRouteVersionListResponse() (response *DescribeConsumerRouteVersionListResponse) {
    response = &DescribeConsumerRouteVersionListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeConsumerRouteVersionList
// 查询消费组灰度路由配置版本列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeConsumerRouteVersionList(request *DescribeConsumerRouteVersionListRequest) (response *DescribeConsumerRouteVersionListResponse, err error) {
    return c.DescribeConsumerRouteVersionListWithContext(context.Background(), request)
}

// DescribeConsumerRouteVersionList
// 查询消费组灰度路由配置版本列表
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeConsumerRouteVersionListWithContext(ctx context.Context, request *DescribeConsumerRouteVersionListRequest) (response *DescribeConsumerRouteVersionListResponse, err error) {
    if request == nil {
        request = NewDescribeConsumerRouteVersionListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeConsumerRouteVersionList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeConsumerRouteVersionList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeConsumerRouteVersionListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeFusionInstanceListRequest() (request *DescribeFusionInstanceListRequest) {
    request = &DescribeFusionInstanceListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeFusionInstanceList")
    
    
    return
}

func NewDescribeFusionInstanceListResponse() (response *DescribeFusionInstanceListResponse) {
    response = &DescribeFusionInstanceListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeFusionInstanceList
// 查询集群列表，支持 4.x 和 5.x 集群，其中 Filters 参数使用说明如下：
//
// 
//
// - InstanceName: 集群名称，支持模糊查询，从本接口返回值或控制台获得
//
// - InstanceId: 集群ID，精确查询，从当前接口或控制台获得
//
// - InstanceType: 集群类型，可参考 [InstanceItem](https://cloud.tencent.com/document/api/1493/96031#InstanceItem) 数据结构，支持多选
//
// - Version: 集群版本，枚举值如下：
//
//     - 4 RocketMQ 4.x 集群
//
//     - 5 RocketMQ 5.x 集群
//
// -  InstanceStatus: 集群状态筛选条件，支持多选，枚举值如下：
//
//     - RUNNING：运行中
//
//     - ABNORMAL：异常
//
//     - OVERDUE：隔离中
//
//     - DESTROYED：已销毁
//
//     - CREATING：创建中
//
//     - MODIFYING：变配中
//
//     - CREATE_FAILURE：创建失败
//
//     - MODIFY_FAILURE：变配失败
//
//     - DELETING：删除中
//
// 
//
// Filters示例：
//
//  [{ "Name": "InstanceId", "Values": ["rmq-72mo3a9o"] }]
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeFusionInstanceList(request *DescribeFusionInstanceListRequest) (response *DescribeFusionInstanceListResponse, err error) {
    return c.DescribeFusionInstanceListWithContext(context.Background(), request)
}

// DescribeFusionInstanceList
// 查询集群列表，支持 4.x 和 5.x 集群，其中 Filters 参数使用说明如下：
//
// 
//
// - InstanceName: 集群名称，支持模糊查询，从本接口返回值或控制台获得
//
// - InstanceId: 集群ID，精确查询，从当前接口或控制台获得
//
// - InstanceType: 集群类型，可参考 [InstanceItem](https://cloud.tencent.com/document/api/1493/96031#InstanceItem) 数据结构，支持多选
//
// - Version: 集群版本，枚举值如下：
//
//     - 4 RocketMQ 4.x 集群
//
//     - 5 RocketMQ 5.x 集群
//
// -  InstanceStatus: 集群状态筛选条件，支持多选，枚举值如下：
//
//     - RUNNING：运行中
//
//     - ABNORMAL：异常
//
//     - OVERDUE：隔离中
//
//     - DESTROYED：已销毁
//
//     - CREATING：创建中
//
//     - MODIFYING：变配中
//
//     - CREATE_FAILURE：创建失败
//
//     - MODIFY_FAILURE：变配失败
//
//     - DELETING：删除中
//
// 
//
// Filters示例：
//
//  [{ "Name": "InstanceId", "Values": ["rmq-72mo3a9o"] }]
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeFusionInstanceListWithContext(ctx context.Context, request *DescribeFusionInstanceListRequest) (response *DescribeFusionInstanceListResponse, err error) {
    if request == nil {
        request = NewDescribeFusionInstanceListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeFusionInstanceList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeFusionInstanceList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeFusionInstanceListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeInstanceRequest() (request *DescribeInstanceRequest) {
    request = &DescribeInstanceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeInstance")
    
    
    return
}

func NewDescribeInstanceResponse() (response *DescribeInstanceResponse) {
    response = &DescribeInstanceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeInstance
// 查询 RocketMQ 5.x 集群信息。
//
// 当前 API 适用集群：5.x 集群。查询 4.x 专享/通用集群信息的接口文档见 [DescribeRocketMQVipInstanceDetail](https://cloud.tencent.com/document/product/1179/86725)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeInstance(request *DescribeInstanceRequest) (response *DescribeInstanceResponse, err error) {
    return c.DescribeInstanceWithContext(context.Background(), request)
}

// DescribeInstance
// 查询 RocketMQ 5.x 集群信息。
//
// 当前 API 适用集群：5.x 集群。查询 4.x 专享/通用集群信息的接口文档见 [DescribeRocketMQVipInstanceDetail](https://cloud.tencent.com/document/product/1179/86725)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeInstanceWithContext(ctx context.Context, request *DescribeInstanceRequest) (response *DescribeInstanceResponse, err error) {
    if request == nil {
        request = NewDescribeInstanceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeInstance")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeInstance require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeInstanceResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeInstanceListRequest() (request *DescribeInstanceListRequest) {
    request = &DescribeInstanceListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeInstanceList")
    
    
    return
}

func NewDescribeInstanceListResponse() (response *DescribeInstanceListResponse) {
    response = &DescribeInstanceListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeInstanceList
// 查询集群列表，仅支持 5.x 集群。Filters参数使用说明如下：
//
// 
//
// - InstanceName 集群名称，支持模糊搜索
//
// - InstanceId 腾讯云 RocketMQ 实例 ID，从 [DescribeFusionInstanceList](https://cloud.tencent.com/document/api/1493/106745) 接口或控制台获得
//
// - InstanceType 集群类型，可参考 [InstanceItem](https://cloud.tencent.com/document/api/1493/96031#InstanceItem) 数据结构，支持多选
//
// - InstanceStatus 集群状态，可参考 [InstanceItem](https://cloud.tencent.com/document/api/1493/96031#InstanceItem) 数据结构，支持多选
//
// 
//
// Filters示例：
//
// [{
//
//     "Name": "InstanceId",
//
//     "Values": ["rmq-72mo3a9o"]
//
// }]
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeInstanceList(request *DescribeInstanceListRequest) (response *DescribeInstanceListResponse, err error) {
    return c.DescribeInstanceListWithContext(context.Background(), request)
}

// DescribeInstanceList
// 查询集群列表，仅支持 5.x 集群。Filters参数使用说明如下：
//
// 
//
// - InstanceName 集群名称，支持模糊搜索
//
// - InstanceId 腾讯云 RocketMQ 实例 ID，从 [DescribeFusionInstanceList](https://cloud.tencent.com/document/api/1493/106745) 接口或控制台获得
//
// - InstanceType 集群类型，可参考 [InstanceItem](https://cloud.tencent.com/document/api/1493/96031#InstanceItem) 数据结构，支持多选
//
// - InstanceStatus 集群状态，可参考 [InstanceItem](https://cloud.tencent.com/document/api/1493/96031#InstanceItem) 数据结构，支持多选
//
// 
//
// Filters示例：
//
// [{
//
//     "Name": "InstanceId",
//
//     "Values": ["rmq-72mo3a9o"]
//
// }]
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) DescribeInstanceListWithContext(ctx context.Context, request *DescribeInstanceListRequest) (response *DescribeInstanceListResponse, err error) {
    if request == nil {
        request = NewDescribeInstanceListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeInstanceList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeInstanceList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeInstanceListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeMessageRequest() (request *DescribeMessageRequest) {
    request = &DescribeMessageRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeMessage")
    
    
    return
}

func NewDescribeMessageResponse() (response *DescribeMessageResponse) {
    response = &DescribeMessageResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeMessage
// 查询消息详情。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询消息详情接口文档见 [DescribeRocketMQMsg](https://cloud.tencent.com/document/product/1179/91055)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MESSAGE = "ResourceNotFound.Message"
func (c *Client) DescribeMessage(request *DescribeMessageRequest) (response *DescribeMessageResponse, err error) {
    return c.DescribeMessageWithContext(context.Background(), request)
}

// DescribeMessage
// 查询消息详情。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询消息详情接口文档见 [DescribeRocketMQMsg](https://cloud.tencent.com/document/product/1179/91055)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MESSAGE = "ResourceNotFound.Message"
func (c *Client) DescribeMessageWithContext(ctx context.Context, request *DescribeMessageRequest) (response *DescribeMessageResponse, err error) {
    if request == nil {
        request = NewDescribeMessageRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeMessage")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeMessage require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeMessageResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeMessageListRequest() (request *DescribeMessageListRequest) {
    request = &DescribeMessageListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeMessageList")
    
    
    return
}

func NewDescribeMessageListResponse() (response *DescribeMessageListResponse) {
    response = &DescribeMessageListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeMessageList
// 查询消息列表。如果查询死信消息，请设置ConsumerGroup参数。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询消息列表接口文档见 [DescribeRocketMQTopicMsgs](https://cloud.tencent.com/document/product/1179/97761)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeMessageList(request *DescribeMessageListRequest) (response *DescribeMessageListResponse, err error) {
    return c.DescribeMessageListWithContext(context.Background(), request)
}

// DescribeMessageList
// 查询消息列表。如果查询死信消息，请设置ConsumerGroup参数。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询消息列表接口文档见 [DescribeRocketMQTopicMsgs](https://cloud.tencent.com/document/product/1179/97761)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeMessageListWithContext(ctx context.Context, request *DescribeMessageListRequest) (response *DescribeMessageListResponse, err error) {
    if request == nil {
        request = NewDescribeMessageListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeMessageList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeMessageList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeMessageListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeMessageTraceRequest() (request *DescribeMessageTraceRequest) {
    request = &DescribeMessageTraceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeMessageTrace")
    
    
    return
}

func NewDescribeMessageTraceResponse() (response *DescribeMessageTraceResponse) {
    response = &DescribeMessageTraceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeMessageTrace
// 根据消息 ID 查询消息轨迹。
//
// 当前 API 适用集群：5.x 集群。4.x 集群查询消息轨迹接口文档见 [DescribeRocketMQMsgTrace](https://cloud.tencent.com/document/product/1179/97760)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MESSAGE = "ResourceNotFound.Message"
func (c *Client) DescribeMessageTrace(request *DescribeMessageTraceRequest) (response *DescribeMessageTraceResponse, err error) {
    return c.DescribeMessageTraceWithContext(context.Background(), request)
}

// DescribeMessageTrace
// 根据消息 ID 查询消息轨迹。
//
// 当前 API 适用集群：5.x 集群。4.x 集群查询消息轨迹接口文档见 [DescribeRocketMQMsgTrace](https://cloud.tencent.com/document/product/1179/97760)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MESSAGE = "ResourceNotFound.Message"
func (c *Client) DescribeMessageTraceWithContext(ctx context.Context, request *DescribeMessageTraceRequest) (response *DescribeMessageTraceResponse, err error) {
    if request == nil {
        request = NewDescribeMessageTraceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeMessageTrace")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeMessageTrace require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeMessageTraceResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeMigratingGroupStatsRequest() (request *DescribeMigratingGroupStatsRequest) {
    request = &DescribeMigratingGroupStatsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeMigratingGroupStats")
    
    
    return
}

func NewDescribeMigratingGroupStatsResponse() (response *DescribeMigratingGroupStatsResponse) {
    response = &DescribeMigratingGroupStatsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeMigratingGroupStats
// 查看迁移消费组的实时信息
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MESSAGE = "ResourceNotFound.Message"
func (c *Client) DescribeMigratingGroupStats(request *DescribeMigratingGroupStatsRequest) (response *DescribeMigratingGroupStatsResponse, err error) {
    return c.DescribeMigratingGroupStatsWithContext(context.Background(), request)
}

// DescribeMigratingGroupStats
// 查看迁移消费组的实时信息
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MESSAGE = "ResourceNotFound.Message"
func (c *Client) DescribeMigratingGroupStatsWithContext(ctx context.Context, request *DescribeMigratingGroupStatsRequest) (response *DescribeMigratingGroupStatsResponse, err error) {
    if request == nil {
        request = NewDescribeMigratingGroupStatsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeMigratingGroupStats")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeMigratingGroupStats require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeMigratingGroupStatsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeMigratingTopicListRequest() (request *DescribeMigratingTopicListRequest) {
    request = &DescribeMigratingTopicListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeMigratingTopicList")
    
    
    return
}

func NewDescribeMigratingTopicListResponse() (response *DescribeMigratingTopicListResponse) {
    response = &DescribeMigratingTopicListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeMigratingTopicList
// 查询Topic迁移状态列表。
//
// 
//
// Filters字段为查询过滤器，支持以下条件：
//
// * TopicName 主题名称，支持模糊查询
//
// * MigrationStatus 迁移状态，可参考[MigratingTopic](https://cloud.tencent.com/document/api/1493/96031#MigratingTopic)数据结构
//
// * Namespace 命名空间，仅4.x集群有效
//
// 
//
// Filters示例：
//
// [{
//
//     "Name": "TopicName",
//
//     "Values": ["topic-a"]
//
// }]
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
func (c *Client) DescribeMigratingTopicList(request *DescribeMigratingTopicListRequest) (response *DescribeMigratingTopicListResponse, err error) {
    return c.DescribeMigratingTopicListWithContext(context.Background(), request)
}

// DescribeMigratingTopicList
// 查询Topic迁移状态列表。
//
// 
//
// Filters字段为查询过滤器，支持以下条件：
//
// * TopicName 主题名称，支持模糊查询
//
// * MigrationStatus 迁移状态，可参考[MigratingTopic](https://cloud.tencent.com/document/api/1493/96031#MigratingTopic)数据结构
//
// * Namespace 命名空间，仅4.x集群有效
//
// 
//
// Filters示例：
//
// [{
//
//     "Name": "TopicName",
//
//     "Values": ["topic-a"]
//
// }]
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
func (c *Client) DescribeMigratingTopicListWithContext(ctx context.Context, request *DescribeMigratingTopicListRequest) (response *DescribeMigratingTopicListResponse, err error) {
    if request == nil {
        request = NewDescribeMigratingTopicListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeMigratingTopicList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeMigratingTopicList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeMigratingTopicListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeMigratingTopicStatsRequest() (request *DescribeMigratingTopicStatsRequest) {
    request = &DescribeMigratingTopicStatsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeMigratingTopicStats")
    
    
    return
}

func NewDescribeMigratingTopicStatsResponse() (response *DescribeMigratingTopicStatsResponse) {
    response = &DescribeMigratingTopicStatsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeMigratingTopicStats
// 用于查询迁移主题的实时数据
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeMigratingTopicStats(request *DescribeMigratingTopicStatsRequest) (response *DescribeMigratingTopicStatsResponse, err error) {
    return c.DescribeMigratingTopicStatsWithContext(context.Background(), request)
}

// DescribeMigratingTopicStats
// 用于查询迁移主题的实时数据
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeMigratingTopicStatsWithContext(ctx context.Context, request *DescribeMigratingTopicStatsRequest) (response *DescribeMigratingTopicStatsResponse, err error) {
    if request == nil {
        request = NewDescribeMigratingTopicStatsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeMigratingTopicStats")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeMigratingTopicStats require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeMigratingTopicStatsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeMigrationTaskListRequest() (request *DescribeMigrationTaskListRequest) {
    request = &DescribeMigrationTaskListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeMigrationTaskList")
    
    
    return
}

func NewDescribeMigrationTaskListResponse() (response *DescribeMigrationTaskListResponse) {
    response = &DescribeMigrationTaskListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeMigrationTaskList
// 获取数据迁移任务列表，Filter参数使用说明如下：
//
// 
//
// TaskId，根据任务ID精确查找
//
// InstanceId，根据实例ID精确查找
//
// Type，根据任务类型精确查找
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeMigrationTaskList(request *DescribeMigrationTaskListRequest) (response *DescribeMigrationTaskListResponse, err error) {
    return c.DescribeMigrationTaskListWithContext(context.Background(), request)
}

// DescribeMigrationTaskList
// 获取数据迁移任务列表，Filter参数使用说明如下：
//
// 
//
// TaskId，根据任务ID精确查找
//
// InstanceId，根据实例ID精确查找
//
// Type，根据任务类型精确查找
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeMigrationTaskListWithContext(ctx context.Context, request *DescribeMigrationTaskListRequest) (response *DescribeMigrationTaskListResponse, err error) {
    if request == nil {
        request = NewDescribeMigrationTaskListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeMigrationTaskList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeMigrationTaskList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeMigrationTaskListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeProducerListRequest() (request *DescribeProducerListRequest) {
    request = &DescribeProducerListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeProducerList")
    
    
    return
}

func NewDescribeProducerListResponse() (response *DescribeProducerListResponse) {
    response = &DescribeProducerListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeProducerList
// 查询主题关联的生产者列表信息，Filters支持以下筛选条件：
//
// - ClientIP，客户端IP
//
// - ClientID，客户端ID
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询生产者客户端列表接口文档见 [DescribeRocketMQProducers](https://cloud.tencent.com/document/api/1179/122749)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProducerList(request *DescribeProducerListRequest) (response *DescribeProducerListResponse, err error) {
    return c.DescribeProducerListWithContext(context.Background(), request)
}

// DescribeProducerList
// 查询主题关联的生产者列表信息，Filters支持以下筛选条件：
//
// - ClientIP，客户端IP
//
// - ClientID，客户端ID
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询生产者客户端列表接口文档见 [DescribeRocketMQProducers](https://cloud.tencent.com/document/api/1179/122749)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProducerListWithContext(ctx context.Context, request *DescribeProducerListRequest) (response *DescribeProducerListResponse, err error) {
    if request == nil {
        request = NewDescribeProducerListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeProducerList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeProducerList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeProducerListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeProductSKUsRequest() (request *DescribeProductSKUsRequest) {
    request = &DescribeProductSKUsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeProductSKUs")
    
    
    return
}

func NewDescribeProductSKUsResponse() (response *DescribeProductSKUsResponse) {
    response = &DescribeProductSKUsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeProductSKUs
// 查询产品售卖规格，针对 RocketMQ 5.x 集群。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProductSKUs(request *DescribeProductSKUsRequest) (response *DescribeProductSKUsResponse, err error) {
    return c.DescribeProductSKUsWithContext(context.Background(), request)
}

// DescribeProductSKUs
// 查询产品售卖规格，针对 RocketMQ 5.x 集群。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeProductSKUsWithContext(ctx context.Context, request *DescribeProductSKUsRequest) (response *DescribeProductSKUsResponse, err error) {
    if request == nil {
        request = NewDescribeProductSKUsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeProductSKUs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeProductSKUs require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeProductSKUsResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeRoleListRequest() (request *DescribeRoleListRequest) {
    request = &DescribeRoleListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeRoleList")
    
    
    return
}

func NewDescribeRoleListResponse() (response *DescribeRoleListResponse) {
    response = &DescribeRoleListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeRoleList
// 查询角色列表，Filter参数使用说明如下：
//
// 
//
// - RoleName 角色名称，支持模糊搜索，从本接口返回值或控制台获得
//
// - AccessKey AccessKey，支持模糊搜索，从本接口返回值或控制台获得
//
// 
//
// Filters示例： 
//
// [{ "Name": "RoleName", "Values": ["test_role"] }]
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询角色列表接口文档见 [DescribeRocketMQRoles](https://cloud.tencent.com/document/product/1179/107534)，查询角色授权列表接口文档见 [DescribeRocketMQEnvironmentRoles](https://cloud.tencent.com/document/product/1179/107535)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeRoleList(request *DescribeRoleListRequest) (response *DescribeRoleListResponse, err error) {
    return c.DescribeRoleListWithContext(context.Background(), request)
}

// DescribeRoleList
// 查询角色列表，Filter参数使用说明如下：
//
// 
//
// - RoleName 角色名称，支持模糊搜索，从本接口返回值或控制台获得
//
// - AccessKey AccessKey，支持模糊搜索，从本接口返回值或控制台获得
//
// 
//
// Filters示例： 
//
// [{ "Name": "RoleName", "Values": ["test_role"] }]
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询角色列表接口文档见 [DescribeRocketMQRoles](https://cloud.tencent.com/document/product/1179/107534)，查询角色授权列表接口文档见 [DescribeRocketMQEnvironmentRoles](https://cloud.tencent.com/document/product/1179/107535)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeRoleListWithContext(ctx context.Context, request *DescribeRoleListRequest) (response *DescribeRoleListResponse, err error) {
    if request == nil {
        request = NewDescribeRoleListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeRoleList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeRoleList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeRoleListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeSmoothMigrationTaskListRequest() (request *DescribeSmoothMigrationTaskListRequest) {
    request = &DescribeSmoothMigrationTaskListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeSmoothMigrationTaskList")
    
    
    return
}

func NewDescribeSmoothMigrationTaskListResponse() (response *DescribeSmoothMigrationTaskListResponse) {
    response = &DescribeSmoothMigrationTaskListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeSmoothMigrationTaskList
// 用于查询平滑迁移任务列表。
//
// 
//
// 查询参数Filters， 支持的字段如下：
//
// * TaskStatus, 任务状态，支持多选 
//
// * ConnectionType，网络连接类型，支持多选，参考[SmoothMigrationTaskItem](https://cloud.tencent.com/document/api/1493/96031#SmoothMigrationTaskItem)的说明
//
// * InstanceId，实例ID，精确搜索 
//
// * TaskName，任务名称，支持模糊搜索
//
// 
//
// Filters示例：
//
// [{
//
//     "Name": "InstanceId",
//
//     "Values": ["rmq-1gzecldfg"]
//
// }]
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeSmoothMigrationTaskList(request *DescribeSmoothMigrationTaskListRequest) (response *DescribeSmoothMigrationTaskListResponse, err error) {
    return c.DescribeSmoothMigrationTaskListWithContext(context.Background(), request)
}

// DescribeSmoothMigrationTaskList
// 用于查询平滑迁移任务列表。
//
// 
//
// 查询参数Filters， 支持的字段如下：
//
// * TaskStatus, 任务状态，支持多选 
//
// * ConnectionType，网络连接类型，支持多选，参考[SmoothMigrationTaskItem](https://cloud.tencent.com/document/api/1493/96031#SmoothMigrationTaskItem)的说明
//
// * InstanceId，实例ID，精确搜索 
//
// * TaskName，任务名称，支持模糊搜索
//
// 
//
// Filters示例：
//
// [{
//
//     "Name": "InstanceId",
//
//     "Values": ["rmq-1gzecldfg"]
//
// }]
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeSmoothMigrationTaskListWithContext(ctx context.Context, request *DescribeSmoothMigrationTaskListRequest) (response *DescribeSmoothMigrationTaskListResponse, err error) {
    if request == nil {
        request = NewDescribeSmoothMigrationTaskListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeSmoothMigrationTaskList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeSmoothMigrationTaskList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeSmoothMigrationTaskListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeSourceClusterGroupListRequest() (request *DescribeSourceClusterGroupListRequest) {
    request = &DescribeSourceClusterGroupListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeSourceClusterGroupList")
    
    
    return
}

func NewDescribeSourceClusterGroupListResponse() (response *DescribeSourceClusterGroupListResponse) {
    response = &DescribeSourceClusterGroupListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeSourceClusterGroupList
// 平滑迁移过程获取源集群group列表接口。
//
// 
//
// Filters字段为查询过滤器，支持以下字段：
//
// * GroupName，消费组名称，支持模糊搜索
//
// * Imported，是否已导入
//
// * ImportStatus，导入状态，参考[SourceClusterGroupConfig](https://cloud.tencent.com/document/api/1493/96031#SourceClusterGroupConfig)的说明
//
// * Namespace，命名空间，仅4.x集群有效
//
// 
//
// Filters示例：
//
// [{
//
//     "Name": "GroupName",
//
//     "Values": ["group-a"]
//
// }]
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeSourceClusterGroupList(request *DescribeSourceClusterGroupListRequest) (response *DescribeSourceClusterGroupListResponse, err error) {
    return c.DescribeSourceClusterGroupListWithContext(context.Background(), request)
}

// DescribeSourceClusterGroupList
// 平滑迁移过程获取源集群group列表接口。
//
// 
//
// Filters字段为查询过滤器，支持以下字段：
//
// * GroupName，消费组名称，支持模糊搜索
//
// * Imported，是否已导入
//
// * ImportStatus，导入状态，参考[SourceClusterGroupConfig](https://cloud.tencent.com/document/api/1493/96031#SourceClusterGroupConfig)的说明
//
// * Namespace，命名空间，仅4.x集群有效
//
// 
//
// Filters示例：
//
// [{
//
//     "Name": "GroupName",
//
//     "Values": ["group-a"]
//
// }]
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_MIGRATIONTASK = "ResourceNotFound.MigrationTask"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
func (c *Client) DescribeSourceClusterGroupListWithContext(ctx context.Context, request *DescribeSourceClusterGroupListRequest) (response *DescribeSourceClusterGroupListResponse, err error) {
    if request == nil {
        request = NewDescribeSourceClusterGroupListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeSourceClusterGroupList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeSourceClusterGroupList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeSourceClusterGroupListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTopicRequest() (request *DescribeTopicRequest) {
    request = &DescribeTopicRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeTopic")
    
    
    return
}

func NewDescribeTopicResponse() (response *DescribeTopicResponse) {
    response = &DescribeTopicResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTopic
// 查询主题详情，Offset和Limit参数是指订阅该主题的消费组查询分页参数，Filter参数使用说明如下：
//
// 
//
// - ConsumerGroup 消费组名称，从 [DescribeConsumerGroupList](https://cloud.tencent.com/document/api/1493/101535) 接口返回的 [ConsumeGroupItem](https://cloud.tencent.com/document/api/1493/96031#ConsumeGroupItem) 或控制台获得。
//
// 
//
// Filters示例： 
//
// [{ "Name": "ConsumerGroup", "Values": ["test_group"] }]
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
func (c *Client) DescribeTopic(request *DescribeTopicRequest) (response *DescribeTopicResponse, err error) {
    return c.DescribeTopicWithContext(context.Background(), request)
}

// DescribeTopic
// 查询主题详情，Offset和Limit参数是指订阅该主题的消费组查询分页参数，Filter参数使用说明如下：
//
// 
//
// - ConsumerGroup 消费组名称，从 [DescribeConsumerGroupList](https://cloud.tencent.com/document/api/1493/101535) 接口返回的 [ConsumeGroupItem](https://cloud.tencent.com/document/api/1493/96031#ConsumeGroupItem) 或控制台获得。
//
// 
//
// Filters示例： 
//
// [{ "Name": "ConsumerGroup", "Values": ["test_group"] }]
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
func (c *Client) DescribeTopicWithContext(ctx context.Context, request *DescribeTopicRequest) (response *DescribeTopicResponse, err error) {
    if request == nil {
        request = NewDescribeTopicRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeTopic")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTopic require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTopicResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTopicListRequest() (request *DescribeTopicListRequest) {
    request = &DescribeTopicListRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeTopicList")
    
    
    return
}

func NewDescribeTopicListResponse() (response *DescribeTopicListResponse) {
    response = &DescribeTopicListResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTopicList
// 获取主题列表，Filter参数使用说明如下：
//
// 
//
// - TopicName 主题名称，支持模糊搜索，从 [DescribeTopicList](https://cloud.tencent.com/document/api/1493/96030) 接口返回的 [TopicItem](https://cloud.tencent.com/document/api/1493/96031#TopicItem) 或控制台获得
//
// - TopicType 主题类型查询，支持多选，参考 [DescribeTopic](https://cloud.tencent.com/document/api/1493/97945) 接口 TopicType 字段
//
// 
//
// Filters示例：
//
//  [{ "Name": "TopicName", "Values": ["test_topic"] }]
//
// 当前 API 适用集群：5.x 集群。4.x 集群的获取主题列表接口文档见 [DescribeRocketMQTopics](https://cloud.tencent.com/document/api/1179/63418)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeTopicList(request *DescribeTopicListRequest) (response *DescribeTopicListResponse, err error) {
    return c.DescribeTopicListWithContext(context.Background(), request)
}

// DescribeTopicList
// 获取主题列表，Filter参数使用说明如下：
//
// 
//
// - TopicName 主题名称，支持模糊搜索，从 [DescribeTopicList](https://cloud.tencent.com/document/api/1493/96030) 接口返回的 [TopicItem](https://cloud.tencent.com/document/api/1493/96031#TopicItem) 或控制台获得
//
// - TopicType 主题类型查询，支持多选，参考 [DescribeTopic](https://cloud.tencent.com/document/api/1493/97945) 接口 TopicType 字段
//
// 
//
// Filters示例：
//
//  [{ "Name": "TopicName", "Values": ["test_topic"] }]
//
// 当前 API 适用集群：5.x 集群。4.x 集群的获取主题列表接口文档见 [DescribeRocketMQTopics](https://cloud.tencent.com/document/api/1179/63418)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeTopicListWithContext(ctx context.Context, request *DescribeTopicListRequest) (response *DescribeTopicListResponse, err error) {
    if request == nil {
        request = NewDescribeTopicListRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeTopicList")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTopicList require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTopicListResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTopicListByGroupRequest() (request *DescribeTopicListByGroupRequest) {
    request = &DescribeTopicListByGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeTopicListByGroup")
    
    
    return
}

func NewDescribeTopicListByGroupResponse() (response *DescribeTopicListByGroupResponse) {
    response = &DescribeTopicListByGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTopicListByGroup
// 查询消费组订阅的主题列表，Filter参数使用说明如下：
//
// 
//
// - TopicName 主题名称，从 [DescribeTopicList](https://cloud.tencent.com/document/api/1493/96030) 接口返回的 [TopicItem](https://cloud.tencent.com/document/api/1493/96031#TopicItem) 或控制台获得。
//
// 
//
// Filters示例： 
//
// [{ "Name": "TopicName", "Values": ["test_topic"] }]
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询消费组订阅的主题列表接口文档见 [DescribeRocketMQTopicsByGroup](https://cloud.tencent.com/document/product/1179/108863)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeTopicListByGroup(request *DescribeTopicListByGroupRequest) (response *DescribeTopicListByGroupResponse, err error) {
    return c.DescribeTopicListByGroupWithContext(context.Background(), request)
}

// DescribeTopicListByGroup
// 查询消费组订阅的主题列表，Filter参数使用说明如下：
//
// 
//
// - TopicName 主题名称，从 [DescribeTopicList](https://cloud.tencent.com/document/api/1493/96030) 接口返回的 [TopicItem](https://cloud.tencent.com/document/api/1493/96031#TopicItem) 或控制台获得。
//
// 
//
// Filters示例： 
//
// [{ "Name": "TopicName", "Values": ["test_topic"] }]
//
// 当前 API 适用集群：5.x 集群。4.x 集群的查询消费组订阅的主题列表接口文档见 [DescribeRocketMQTopicsByGroup](https://cloud.tencent.com/document/product/1179/108863)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
func (c *Client) DescribeTopicListByGroupWithContext(ctx context.Context, request *DescribeTopicListByGroupRequest) (response *DescribeTopicListByGroupResponse, err error) {
    if request == nil {
        request = NewDescribeTopicListByGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeTopicListByGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTopicListByGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTopicListByGroupResponse()
    err = c.Send(request, response)
    return
}

func NewDescribeTopicStatsRequest() (request *DescribeTopicStatsRequest) {
    request = &DescribeTopicStatsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DescribeTopicStats")
    
    
    return
}

func NewDescribeTopicStatsResponse() (response *DescribeTopicStatsResponse) {
    response = &DescribeTopicStatsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DescribeTopicStats
// 获取主题队列级别的消费详情
//
// 当前 API 适用集群：5.x 铂金版集群
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DescribeTopicStats(request *DescribeTopicStatsRequest) (response *DescribeTopicStatsResponse, err error) {
    return c.DescribeTopicStatsWithContext(context.Background(), request)
}

// DescribeTopicStats
// 获取主题队列级别的消费详情
//
// 当前 API 适用集群：5.x 铂金版集群
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DescribeTopicStatsWithContext(ctx context.Context, request *DescribeTopicStatsRequest) (response *DescribeTopicStatsResponse, err error) {
    if request == nil {
        request = NewDescribeTopicStatsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DescribeTopicStats")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DescribeTopicStats require credential")
    }

    request.SetContext(ctx)
    
    response = NewDescribeTopicStatsResponse()
    err = c.Send(request, response)
    return
}

func NewDoHealthCheckOnMigratingTopicRequest() (request *DoHealthCheckOnMigratingTopicRequest) {
    request = &DoHealthCheckOnMigratingTopicRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "DoHealthCheckOnMigratingTopic")
    
    
    return
}

func NewDoHealthCheckOnMigratingTopicResponse() (response *DoHealthCheckOnMigratingTopicResponse) {
    response = &DoHealthCheckOnMigratingTopicResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// DoHealthCheckOnMigratingTopic
// 检查迁移中的主题是否处于正常状态，只有处于正常状态的主题，才可以进入下一个迁移阶段
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DoHealthCheckOnMigratingTopic(request *DoHealthCheckOnMigratingTopicRequest) (response *DoHealthCheckOnMigratingTopicResponse, err error) {
    return c.DoHealthCheckOnMigratingTopicWithContext(context.Background(), request)
}

// DoHealthCheckOnMigratingTopic
// 检查迁移中的主题是否处于正常状态，只有处于正常状态的主题，才可以进入下一个迁移阶段
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) DoHealthCheckOnMigratingTopicWithContext(ctx context.Context, request *DoHealthCheckOnMigratingTopicRequest) (response *DoHealthCheckOnMigratingTopicResponse, err error) {
    if request == nil {
        request = NewDoHealthCheckOnMigratingTopicRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "DoHealthCheckOnMigratingTopic")
    
    if c.GetCredential() == nil {
        return nil, errors.New("DoHealthCheckOnMigratingTopic require credential")
    }

    request.SetContext(ctx)
    
    response = NewDoHealthCheckOnMigratingTopicResponse()
    err = c.Send(request, response)
    return
}

func NewImportSourceClusterConsumerGroupsRequest() (request *ImportSourceClusterConsumerGroupsRequest) {
    request = &ImportSourceClusterConsumerGroupsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "ImportSourceClusterConsumerGroups")
    
    
    return
}

func NewImportSourceClusterConsumerGroupsResponse() (response *ImportSourceClusterConsumerGroupsResponse) {
    response = &ImportSourceClusterConsumerGroupsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ImportSourceClusterConsumerGroups
// 导入消费者组列表
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ImportSourceClusterConsumerGroups(request *ImportSourceClusterConsumerGroupsRequest) (response *ImportSourceClusterConsumerGroupsResponse, err error) {
    return c.ImportSourceClusterConsumerGroupsWithContext(context.Background(), request)
}

// ImportSourceClusterConsumerGroups
// 导入消费者组列表
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ImportSourceClusterConsumerGroupsWithContext(ctx context.Context, request *ImportSourceClusterConsumerGroupsRequest) (response *ImportSourceClusterConsumerGroupsResponse, err error) {
    if request == nil {
        request = NewImportSourceClusterConsumerGroupsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "ImportSourceClusterConsumerGroups")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ImportSourceClusterConsumerGroups require credential")
    }

    request.SetContext(ctx)
    
    response = NewImportSourceClusterConsumerGroupsResponse()
    err = c.Send(request, response)
    return
}

func NewImportSourceClusterTopicsRequest() (request *ImportSourceClusterTopicsRequest) {
    request = &ImportSourceClusterTopicsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "ImportSourceClusterTopics")
    
    
    return
}

func NewImportSourceClusterTopicsResponse() (response *ImportSourceClusterTopicsResponse) {
    response = &ImportSourceClusterTopicsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ImportSourceClusterTopics
// 导入topic列表
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ImportSourceClusterTopics(request *ImportSourceClusterTopicsRequest) (response *ImportSourceClusterTopicsResponse, err error) {
    return c.ImportSourceClusterTopicsWithContext(context.Background(), request)
}

// ImportSourceClusterTopics
// 导入topic列表
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ImportSourceClusterTopicsWithContext(ctx context.Context, request *ImportSourceClusterTopicsRequest) (response *ImportSourceClusterTopicsResponse, err error) {
    if request == nil {
        request = NewImportSourceClusterTopicsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "ImportSourceClusterTopics")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ImportSourceClusterTopics require credential")
    }

    request.SetContext(ctx)
    
    response = NewImportSourceClusterTopicsResponse()
    err = c.Send(request, response)
    return
}

func NewModifyConsumerGroupRequest() (request *ModifyConsumerGroupRequest) {
    request = &ModifyConsumerGroupRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "ModifyConsumerGroup")
    
    
    return
}

func NewModifyConsumerGroupResponse() (response *ModifyConsumerGroupResponse) {
    response = &ModifyConsumerGroupResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyConsumerGroup
// 修改消费组属性。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的修改消费组属性接口文档见 [ModifyRocketMQGroup](https://cloud.tencent.com/document/api/1179/63416)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ModifyConsumerGroup(request *ModifyConsumerGroupRequest) (response *ModifyConsumerGroupResponse, err error) {
    return c.ModifyConsumerGroupWithContext(context.Background(), request)
}

// ModifyConsumerGroup
// 修改消费组属性。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的修改消费组属性接口文档见 [ModifyRocketMQGroup](https://cloud.tencent.com/document/api/1179/63416)。
//
// 可能返回的错误码:
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ModifyConsumerGroupWithContext(ctx context.Context, request *ModifyConsumerGroupRequest) (response *ModifyConsumerGroupResponse, err error) {
    if request == nil {
        request = NewModifyConsumerGroupRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "ModifyConsumerGroup")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyConsumerGroup require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyConsumerGroupResponse()
    err = c.Send(request, response)
    return
}

func NewModifyInstanceRequest() (request *ModifyInstanceRequest) {
    request = &ModifyInstanceRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "ModifyInstance")
    
    
    return
}

func NewModifyInstanceResponse() (response *ModifyInstanceResponse) {
    response = &ModifyInstanceResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyInstance
// 修改 RocketMQ 5.x 集群属性，仅支持修改运行中的集群。
//
// 当前 API 适用集群：5.x 集群。修改 4.x 集群属性的接口文档见 [ModifyRocketMQInstance](https://cloud.tencent.com/document/product/1179/108862)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_INSTANCENOTREADY = "FailedOperation.InstanceNotReady"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNSUPPORTEDOPERATION_INSTANCETOPICNUMDOWNGRADE = "UnsupportedOperation.InstanceTopicNumDowngrade"
func (c *Client) ModifyInstance(request *ModifyInstanceRequest) (response *ModifyInstanceResponse, err error) {
    return c.ModifyInstanceWithContext(context.Background(), request)
}

// ModifyInstance
// 修改 RocketMQ 5.x 集群属性，仅支持修改运行中的集群。
//
// 当前 API 适用集群：5.x 集群。修改 4.x 集群属性的接口文档见 [ModifyRocketMQInstance](https://cloud.tencent.com/document/product/1179/108862)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  FAILEDOPERATION_INSTANCENOTREADY = "FailedOperation.InstanceNotReady"
//  RESOURCEUNAVAILABLE = "ResourceUnavailable"
//  UNSUPPORTEDOPERATION_INSTANCETOPICNUMDOWNGRADE = "UnsupportedOperation.InstanceTopicNumDowngrade"
func (c *Client) ModifyInstanceWithContext(ctx context.Context, request *ModifyInstanceRequest) (response *ModifyInstanceResponse, err error) {
    if request == nil {
        request = NewModifyInstanceRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "ModifyInstance")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyInstance require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyInstanceResponse()
    err = c.Send(request, response)
    return
}

func NewModifyInstanceEndpointRequest() (request *ModifyInstanceEndpointRequest) {
    request = &ModifyInstanceEndpointRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "ModifyInstanceEndpoint")
    
    
    return
}

func NewModifyInstanceEndpointResponse() (response *ModifyInstanceEndpointResponse) {
    response = &ModifyInstanceEndpointResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyInstanceEndpoint
// 修改 RocketMQ 5.x 集群接入点，操作前请先确认接入点已存在。
//
// 可能返回的错误码:
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND_ENDPOINT = "ResourceNotFound.Endpoint"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ModifyInstanceEndpoint(request *ModifyInstanceEndpointRequest) (response *ModifyInstanceEndpointResponse, err error) {
    return c.ModifyInstanceEndpointWithContext(context.Background(), request)
}

// ModifyInstanceEndpoint
// 修改 RocketMQ 5.x 集群接入点，操作前请先确认接入点已存在。
//
// 可能返回的错误码:
//  OPERATIONDENIED = "OperationDenied"
//  RESOURCENOTFOUND_ENDPOINT = "ResourceNotFound.Endpoint"
//  UNSUPPORTEDOPERATION = "UnsupportedOperation"
func (c *Client) ModifyInstanceEndpointWithContext(ctx context.Context, request *ModifyInstanceEndpointRequest) (response *ModifyInstanceEndpointResponse, err error) {
    if request == nil {
        request = NewModifyInstanceEndpointRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "ModifyInstanceEndpoint")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyInstanceEndpoint require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyInstanceEndpointResponse()
    err = c.Send(request, response)
    return
}

func NewModifyRoleRequest() (request *ModifyRoleRequest) {
    request = &ModifyRoleRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "ModifyRole")
    
    
    return
}

func NewModifyRoleResponse() (response *ModifyRoleResponse) {
    response = &ModifyRoleResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyRole
// 修改角色。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的修改角色接口文档见 [ModifyRocketMQRole](https://cloud.tencent.com/document/product/1179/107532)，修改角色的授权接口文档见 [ModifyRocketMQEnvironmentRole](https://cloud.tencent.com/document/product/1179/107533)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_ROLE = "ResourceNotFound.Role"
func (c *Client) ModifyRole(request *ModifyRoleRequest) (response *ModifyRoleResponse, err error) {
    return c.ModifyRoleWithContext(context.Background(), request)
}

// ModifyRole
// 修改角色。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的修改角色接口文档见 [ModifyRocketMQRole](https://cloud.tencent.com/document/product/1179/107532)，修改角色的授权接口文档见 [ModifyRocketMQEnvironmentRole](https://cloud.tencent.com/document/product/1179/107533)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCENOTFOUND_INSTANCE = "ResourceNotFound.Instance"
//  RESOURCENOTFOUND_ROLE = "ResourceNotFound.Role"
func (c *Client) ModifyRoleWithContext(ctx context.Context, request *ModifyRoleRequest) (response *ModifyRoleResponse, err error) {
    if request == nil {
        request = NewModifyRoleRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "ModifyRole")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyRole require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyRoleResponse()
    err = c.Send(request, response)
    return
}

func NewModifyTopicRequest() (request *ModifyTopicRequest) {
    request = &ModifyTopicRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "ModifyTopic")
    
    
    return
}

func NewModifyTopicResponse() (response *ModifyTopicResponse) {
    response = &ModifyTopicResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ModifyTopic
// 修改主题属性。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的修改主题属性接口文档见 [ModifyRocketMQTopic](https://cloud.tencent.com/document/api/1179/63414)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) ModifyTopic(request *ModifyTopicRequest) (response *ModifyTopicResponse, err error) {
    return c.ModifyTopicWithContext(context.Background(), request)
}

// ModifyTopic
// 修改主题属性。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的修改主题属性接口文档见 [ModifyRocketMQTopic](https://cloud.tencent.com/document/api/1179/63414)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) ModifyTopicWithContext(ctx context.Context, request *ModifyTopicRequest) (response *ModifyTopicResponse, err error) {
    if request == nil {
        request = NewModifyTopicRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "ModifyTopic")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ModifyTopic require credential")
    }

    request.SetContext(ctx)
    
    response = NewModifyTopicResponse()
    err = c.Send(request, response)
    return
}

func NewPutConsumerRouteConfigRequest() (request *PutConsumerRouteConfigRequest) {
    request = &PutConsumerRouteConfigRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "PutConsumerRouteConfig")
    
    
    return
}

func NewPutConsumerRouteConfigResponse() (response *PutConsumerRouteConfigResponse) {
    response = &PutConsumerRouteConfigResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// PutConsumerRouteConfig
// 写入消费组灰度路由配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) PutConsumerRouteConfig(request *PutConsumerRouteConfigRequest) (response *PutConsumerRouteConfigResponse, err error) {
    return c.PutConsumerRouteConfigWithContext(context.Background(), request)
}

// PutConsumerRouteConfig
// 写入消费组灰度路由配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) PutConsumerRouteConfigWithContext(ctx context.Context, request *PutConsumerRouteConfigRequest) (response *PutConsumerRouteConfigResponse, err error) {
    if request == nil {
        request = NewPutConsumerRouteConfigRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "PutConsumerRouteConfig")
    
    if c.GetCredential() == nil {
        return nil, errors.New("PutConsumerRouteConfig require credential")
    }

    request.SetContext(ctx)
    
    response = NewPutConsumerRouteConfigResponse()
    err = c.Send(request, response)
    return
}

func NewPutConsumerRouteConfigsRequest() (request *PutConsumerRouteConfigsRequest) {
    request = &PutConsumerRouteConfigsRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "PutConsumerRouteConfigs")
    
    
    return
}

func NewPutConsumerRouteConfigsResponse() (response *PutConsumerRouteConfigsResponse) {
    response = &PutConsumerRouteConfigsResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// PutConsumerRouteConfigs
// 批量写入消费组灰度路由配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) PutConsumerRouteConfigs(request *PutConsumerRouteConfigsRequest) (response *PutConsumerRouteConfigsResponse, err error) {
    return c.PutConsumerRouteConfigsWithContext(context.Background(), request)
}

// PutConsumerRouteConfigs
// 批量写入消费组灰度路由配置
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) PutConsumerRouteConfigsWithContext(ctx context.Context, request *PutConsumerRouteConfigsRequest) (response *PutConsumerRouteConfigsResponse, err error) {
    if request == nil {
        request = NewPutConsumerRouteConfigsRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "PutConsumerRouteConfigs")
    
    if c.GetCredential() == nil {
        return nil, errors.New("PutConsumerRouteConfigs require credential")
    }

    request.SetContext(ctx)
    
    response = NewPutConsumerRouteConfigsResponse()
    err = c.Send(request, response)
    return
}

func NewRemoveMigratingTopicRequest() (request *RemoveMigratingTopicRequest) {
    request = &RemoveMigratingTopicRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "RemoveMigratingTopic")
    
    
    return
}

func NewRemoveMigratingTopicResponse() (response *RemoveMigratingTopicResponse) {
    response = &RemoveMigratingTopicResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RemoveMigratingTopic
// 从迁移列表中移除主题，仅当主题处于初始状态时有效
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) RemoveMigratingTopic(request *RemoveMigratingTopicRequest) (response *RemoveMigratingTopicResponse, err error) {
    return c.RemoveMigratingTopicWithContext(context.Background(), request)
}

// RemoveMigratingTopic
// 从迁移列表中移除主题，仅当主题处于初始状态时有效
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) RemoveMigratingTopicWithContext(ctx context.Context, request *RemoveMigratingTopicRequest) (response *RemoveMigratingTopicResponse, err error) {
    if request == nil {
        request = NewRemoveMigratingTopicRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "RemoveMigratingTopic")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RemoveMigratingTopic require credential")
    }

    request.SetContext(ctx)
    
    response = NewRemoveMigratingTopicResponse()
    err = c.Send(request, response)
    return
}

func NewResendDeadLetterMessageRequest() (request *ResendDeadLetterMessageRequest) {
    request = &ResendDeadLetterMessageRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "ResendDeadLetterMessage")
    
    
    return
}

func NewResendDeadLetterMessageResponse() (response *ResendDeadLetterMessageResponse) {
    response = &ResendDeadLetterMessageResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ResendDeadLetterMessage
// 重新发送死信消息。
//
// 当前 API 适用集群：5.x集群。4.x 集群的重发死信消息接口文档见 [RetryRocketMQDlqMessage](https://cloud.tencent.com/document/api/1179/114595)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) ResendDeadLetterMessage(request *ResendDeadLetterMessageRequest) (response *ResendDeadLetterMessageResponse, err error) {
    return c.ResendDeadLetterMessageWithContext(context.Background(), request)
}

// ResendDeadLetterMessage
// 重新发送死信消息。
//
// 当前 API 适用集群：5.x集群。4.x 集群的重发死信消息接口文档见 [RetryRocketMQDlqMessage](https://cloud.tencent.com/document/api/1179/114595)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) ResendDeadLetterMessageWithContext(ctx context.Context, request *ResendDeadLetterMessageRequest) (response *ResendDeadLetterMessageResponse, err error) {
    if request == nil {
        request = NewResendDeadLetterMessageRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "ResendDeadLetterMessage")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ResendDeadLetterMessage require credential")
    }

    request.SetContext(ctx)
    
    response = NewResendDeadLetterMessageResponse()
    err = c.Send(request, response)
    return
}

func NewResetConsumerGroupOffsetRequest() (request *ResetConsumerGroupOffsetRequest) {
    request = &ResetConsumerGroupOffsetRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "ResetConsumerGroupOffset")
    
    
    return
}

func NewResetConsumerGroupOffsetResponse() (response *ResetConsumerGroupOffsetResponse) {
    response = &ResetConsumerGroupOffsetResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// ResetConsumerGroupOffset
// 重置消费位点。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的重置消费位点接口文档见 [ResetRocketMQConsumerOffSet](https://cloud.tencent.com/document/api/1179/71662)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) ResetConsumerGroupOffset(request *ResetConsumerGroupOffsetRequest) (response *ResetConsumerGroupOffsetResponse, err error) {
    return c.ResetConsumerGroupOffsetWithContext(context.Background(), request)
}

// ResetConsumerGroupOffset
// 重置消费位点。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的重置消费位点接口文档见 [ResetRocketMQConsumerOffSet](https://cloud.tencent.com/document/api/1179/71662)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) ResetConsumerGroupOffsetWithContext(ctx context.Context, request *ResetConsumerGroupOffsetRequest) (response *ResetConsumerGroupOffsetResponse, err error) {
    if request == nil {
        request = NewResetConsumerGroupOffsetRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "ResetConsumerGroupOffset")
    
    if c.GetCredential() == nil {
        return nil, errors.New("ResetConsumerGroupOffset require credential")
    }

    request.SetContext(ctx)
    
    response = NewResetConsumerGroupOffsetResponse()
    err = c.Send(request, response)
    return
}

func NewRollbackMigratingTopicStageRequest() (request *RollbackMigratingTopicStageRequest) {
    request = &RollbackMigratingTopicStageRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "RollbackMigratingTopicStage")
    
    
    return
}

func NewRollbackMigratingTopicStageResponse() (response *RollbackMigratingTopicStageResponse) {
    response = &RollbackMigratingTopicStageResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// RollbackMigratingTopicStage
// 回滚正在迁移的主题至前一个阶段
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) RollbackMigratingTopicStage(request *RollbackMigratingTopicStageRequest) (response *RollbackMigratingTopicStageResponse, err error) {
    return c.RollbackMigratingTopicStageWithContext(context.Background(), request)
}

// RollbackMigratingTopicStage
// 回滚正在迁移的主题至前一个阶段
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
func (c *Client) RollbackMigratingTopicStageWithContext(ctx context.Context, request *RollbackMigratingTopicStageRequest) (response *RollbackMigratingTopicStageResponse, err error) {
    if request == nil {
        request = NewRollbackMigratingTopicStageRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "RollbackMigratingTopicStage")
    
    if c.GetCredential() == nil {
        return nil, errors.New("RollbackMigratingTopicStage require credential")
    }

    request.SetContext(ctx)
    
    response = NewRollbackMigratingTopicStageResponse()
    err = c.Send(request, response)
    return
}

func NewSendMessageRequest() (request *SendMessageRequest) {
    request = &SendMessageRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "SendMessage")
    
    
    return
}

func NewSendMessageResponse() (response *SendMessageResponse) {
    response = &SendMessageResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// SendMessage
// 发送 RocketMQ 消息，该接口仅用于控制台发送少量测试消息，不保证 SLA，且云 API 存在限流，在真实业务场景下，请使用 RocketMQ SDK 发送消息。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的发送消息接口文档见 [SendRocketMQMessage](https://cloud.tencent.com/document/api/1179/94179)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
func (c *Client) SendMessage(request *SendMessageRequest) (response *SendMessageResponse, err error) {
    return c.SendMessageWithContext(context.Background(), request)
}

// SendMessage
// 发送 RocketMQ 消息，该接口仅用于控制台发送少量测试消息，不保证 SLA，且云 API 存在限流，在真实业务场景下，请使用 RocketMQ SDK 发送消息。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的发送消息接口文档见 [SendRocketMQMessage](https://cloud.tencent.com/document/api/1179/94179)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  RESOURCENOTFOUND_TOPIC = "ResourceNotFound.Topic"
func (c *Client) SendMessageWithContext(ctx context.Context, request *SendMessageRequest) (response *SendMessageResponse, err error) {
    if request == nil {
        request = NewSendMessageRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "SendMessage")
    
    if c.GetCredential() == nil {
        return nil, errors.New("SendMessage require credential")
    }

    request.SetContext(ctx)
    
    response = NewSendMessageResponse()
    err = c.Send(request, response)
    return
}

func NewVerifyMessageConsumptionRequest() (request *VerifyMessageConsumptionRequest) {
    request = &VerifyMessageConsumptionRequest{
        BaseRequest: &tchttp.BaseRequest{},
    }
    
    request.Init().WithApiInfo("trocket", APIVersion, "VerifyMessageConsumption")
    
    
    return
}

func NewVerifyMessageConsumptionResponse() (response *VerifyMessageConsumptionResponse) {
    response = &VerifyMessageConsumptionResponse{
        BaseResponse: &tchttp.BaseResponse{},
    } 
    return

}

// VerifyMessageConsumption
// 消息消费验证。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的消息消费验证接口文档见 [VerifyRocketMQConsume](https://cloud.tencent.com/document/api/1179/101061)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  UNSUPPORTEDOPERATION_UNSUPPORTEDCONSUMERTYPE = "UnsupportedOperation.UnsupportedConsumerType"
func (c *Client) VerifyMessageConsumption(request *VerifyMessageConsumptionRequest) (response *VerifyMessageConsumptionResponse, err error) {
    return c.VerifyMessageConsumptionWithContext(context.Background(), request)
}

// VerifyMessageConsumption
// 消息消费验证。
//
// 当前 API 适用集群：5.x 集群。4.x 集群的消息消费验证接口文档见 [VerifyRocketMQConsume](https://cloud.tencent.com/document/api/1179/101061)。
//
// 可能返回的错误码:
//  FAILEDOPERATION = "FailedOperation"
//  UNSUPPORTEDOPERATION_UNSUPPORTEDCONSUMERTYPE = "UnsupportedOperation.UnsupportedConsumerType"
func (c *Client) VerifyMessageConsumptionWithContext(ctx context.Context, request *VerifyMessageConsumptionRequest) (response *VerifyMessageConsumptionResponse, err error) {
    if request == nil {
        request = NewVerifyMessageConsumptionRequest()
    }
    c.InitBaseRequest(&request.BaseRequest, "trocket", APIVersion, "VerifyMessageConsumption")
    
    if c.GetCredential() == nil {
        return nil, errors.New("VerifyMessageConsumption require credential")
    }

    request.SetContext(ctx)
    
    response = NewVerifyMessageConsumptionResponse()
    err = c.Send(request, response)
    return
}
