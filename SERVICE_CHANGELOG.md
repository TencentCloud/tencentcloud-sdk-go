# Release v1.3.225

## 腾讯云智能体开发平台(adp) 版本：2026-05-20

### 第 44 次发布

发布时间：2026-12-01 01:03:38

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AppTriggerGongfengWebhookConfig](https://cloud.tencent.com/document/api/1759/132545#AppTriggerGongfengWebhookConfig)

	* 新增成员：ProjectName

* [AppTriggerTAPDWebhookConfig](https://cloud.tencent.com/document/api/1759/132545#AppTriggerTAPDWebhookConfig)

	* 新增成员：ProjectName


### 第 43 次发布

发布时间：2026-11-26 01:03:47

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [ConnectorKnowledgeScope](https://cloud.tencent.com/document/api/1759/132545#ConnectorKnowledgeScope)
* [ConnectorResource](https://cloud.tencent.com/document/api/1759/132545#ConnectorResource)
* [ConnectorResourceRef](https://cloud.tencent.com/document/api/1759/132545#ConnectorResourceRef)

修改数据结构：

* [AgentPluginConfig](https://cloud.tencent.com/document/api/1759/132545#AgentPluginConfig)

	* 新增成员：KnowledgeScope

* [DocParseConfig](https://cloud.tencent.com/document/api/1759/132545#DocParseConfig)

	* 新增成员：ParseStrategy


### 第 42 次发布

发布时间：2026-11-25 01:03:26

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAppTrigger](https://cloud.tencent.com/document/api/1759/135012)

	* 新增入参：AgentId

* [ModifyAppTrigger](https://cloud.tencent.com/document/api/1759/134999)

	* 新增出参：Credential


新增数据结构：

* [AppTriggerGongfengWebhookConfig](https://cloud.tencent.com/document/api/1759/132545#AppTriggerGongfengWebhookConfig)
* [AppTriggerTAPDWebhookConfig](https://cloud.tencent.com/document/api/1759/132545#AppTriggerTAPDWebhookConfig)
* [AppTriggerWebhookConfigExt](https://cloud.tencent.com/document/api/1759/132545#AppTriggerWebhookConfigExt)
* [AppTriggerWebhookCredential](https://cloud.tencent.com/document/api/1759/132545#AppTriggerWebhookCredential)
* [FileSplitModel](https://cloud.tencent.com/document/api/1759/132545#FileSplitModel)
* [HeaderExtractModel](https://cloud.tencent.com/document/api/1759/132545#HeaderExtractModel)

修改数据结构：

* [AppModelConfig](https://cloud.tencent.com/document/api/1759/132545#AppModelConfig)

	* 新增成员：FileSplitModel, HeaderExtractModel

* [AppTrigger](https://cloud.tencent.com/document/api/1759/132545#AppTrigger)

	* 新增成员：AgentId

* [AppTriggerSummary](https://cloud.tencent.com/document/api/1759/132545#AppTriggerSummary)

	* 新增成员：WebhookProvider

* [AppTriggerWebhookConfig](https://cloud.tencent.com/document/api/1759/132545#AppTriggerWebhookConfig)

	* 新增成员：WebhookConfigExt, WebhookProvider

* [Variable](https://cloud.tencent.com/document/api/1759/132545#Variable)

	* 新增成员：ValueScope


### 第 41 次发布

发布时间：2026-11-24 11:04:59

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreatePromptTemplate](https://cloud.tencent.com/document/api/1759/141304)
* [CreatePromptTemplateLabel](https://cloud.tencent.com/document/api/1759/141303)
* [DeletePromptTemplate](https://cloud.tencent.com/document/api/1759/141302)
* [DeletePromptTemplateLabel](https://cloud.tencent.com/document/api/1759/141301)
* [DescribePromptTemplate](https://cloud.tencent.com/document/api/1759/141300)
* [DescribePromptTemplateCategoryList](https://cloud.tencent.com/document/api/1759/141299)
* [DescribePromptTemplateLabelList](https://cloud.tencent.com/document/api/1759/141298)
* [DescribePromptTemplateSummaryList](https://cloud.tencent.com/document/api/1759/141297)
* [FavoritePromptTemplate](https://cloud.tencent.com/document/api/1759/141296)
* [ModifyPromptTemplate](https://cloud.tencent.com/document/api/1759/141295)
* [UnfavoritePromptTemplate](https://cloud.tencent.com/document/api/1759/141294)

新增数据结构：

* [Audit](https://cloud.tencent.com/document/api/1759/132545#Audit)
* [PromptTemplate](https://cloud.tencent.com/document/api/1759/132545#PromptTemplate)
* [PromptTemplateCategory](https://cloud.tencent.com/document/api/1759/132545#PromptTemplateCategory)
* [PromptTemplateCategoryGroup](https://cloud.tencent.com/document/api/1759/132545#PromptTemplateCategoryGroup)
* [PromptTemplateLabel](https://cloud.tencent.com/document/api/1759/132545#PromptTemplateLabel)
* [PromptTemplateProfile](https://cloud.tencent.com/document/api/1759/132545#PromptTemplateProfile)
* [PromptTemplateSpec](https://cloud.tencent.com/document/api/1759/132545#PromptTemplateSpec)
* [PromptTemplateSummary](https://cloud.tencent.com/document/api/1759/132545#PromptTemplateSummary)



## Agent 沙箱服务(ags) 版本：2025-09-20

### 第 42 次发布

发布时间：2026-11-27 01:07:08

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [SandboxInstance](https://cloud.tencent.com/document/api/1814/124823#SandboxInstance)

	* 新增成员：SubAccountUin


### 第 41 次发布

发布时间：2026-11-26 01:05:30

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreatePreCacheImageTask](https://cloud.tencent.com/document/api/1814/127508)

	* 新增入参：IdleTTL

* [DescribePreCacheImageTask](https://cloud.tencent.com/document/api/1814/127507)

	* 新增出参：IdleTTL, ExpireTime


### 第 40 次发布

发布时间：2026-11-20 19:48:37

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreatePreCacheImageCleanupPolicy](https://cloud.tencent.com/document/api/1814/141176)
* [DeletePreCacheImageCleanupPolicy](https://cloud.tencent.com/document/api/1814/141175)
* [DescribePreCacheImageCleanupPolicyList](https://cloud.tencent.com/document/api/1814/141174)
* [UpdatePreCacheImageCleanupPolicy](https://cloud.tencent.com/document/api/1814/141173)

修改接口：

* [StartSandboxInstance](https://cloud.tencent.com/document/api/1814/124816)

	* 新增入参：StorageMounts


新增数据结构：

* [PreCacheImageCleanupPolicy](https://cloud.tencent.com/document/api/1814/124823#PreCacheImageCleanupPolicy)



## T-Sec-DDoS防护(Anti-DDoS)(antiddos) 版本：2025-09-03

### 第 2 次发布

发布时间：2026-11-27 01:09:15

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateProtection](https://cloud.tencent.com/document/api/297/141404)
* [DeleteProtection](https://cloud.tencent.com/document/api/297/141403)
* [DescribeDDoSProtectionPolicy](https://cloud.tencent.com/document/api/297/141407)
* [DescribeProtectionResources](https://cloud.tencent.com/document/api/297/141399)
* [DescribeProtections](https://cloud.tencent.com/document/api/297/141402)
* [DescribeResourceProtections](https://cloud.tencent.com/document/api/297/141398)
* [ModifyDDoSProtectionPolicy](https://cloud.tencent.com/document/api/297/141406)
* [ModifyProtection](https://cloud.tencent.com/document/api/297/141401)
* [ModifyProtectionResource](https://cloud.tencent.com/document/api/297/141397)

新增数据结构：

* [AbnormalConnectCondition](https://cloud.tencent.com/document/api/297/131106#AbnormalConnectCondition)
* [AbnormalConnectionLimit](https://cloud.tencent.com/document/api/297/131106#AbnormalConnectionLimit)
* [ConnectionProtectionConfig](https://cloud.tencent.com/document/api/297/131106#ConnectionProtectionConfig)
* [DefaultProtectionConfig](https://cloud.tencent.com/document/api/297/131106#DefaultProtectionConfig)
* [GeoBlockingConfig](https://cloud.tencent.com/document/api/297/131106#GeoBlockingConfig)
* [IPACLRule](https://cloud.tencent.com/document/api/297/131106#IPACLRule)
* [IPACLRules](https://cloud.tencent.com/document/api/297/131106#IPACLRules)
* [PacketFilterCondition](https://cloud.tencent.com/document/api/297/131106#PacketFilterCondition)
* [PacketFilterRule](https://cloud.tencent.com/document/api/297/131106#PacketFilterRule)
* [PacketFilterRules](https://cloud.tencent.com/document/api/297/131106#PacketFilterRules)
* [PacketMatchContent](https://cloud.tencent.com/document/api/297/131106#PacketMatchContent)
* [PortACLRule](https://cloud.tencent.com/document/api/297/131106#PortACLRule)
* [PortACLRules](https://cloud.tencent.com/document/api/297/131106#PortACLRules)
* [PortRange](https://cloud.tencent.com/document/api/297/131106#PortRange)
* [ProtectionFilter](https://cloud.tencent.com/document/api/297/131106#ProtectionFilter)
* [ProtectionInfo](https://cloud.tencent.com/document/api/297/131106#ProtectionInfo)
* [ProtectionPolicy](https://cloud.tencent.com/document/api/297/131106#ProtectionPolicy)
* [ProtocolBlockingConfig](https://cloud.tencent.com/document/api/297/131106#ProtocolBlockingConfig)
* [ResourceInfo](https://cloud.tencent.com/document/api/297/131106#ResourceInfo)
* [ResourceProtection](https://cloud.tencent.com/document/api/297/131106#ResourceProtection)
* [SizeRange](https://cloud.tencent.com/document/api/297/131106#SizeRange)
* [SpeedLimitRule](https://cloud.tencent.com/document/api/297/131106#SpeedLimitRule)
* [SpeedLimitRules](https://cloud.tencent.com/document/api/297/131106#SpeedLimitRules)
* [TagInfo](https://cloud.tencent.com/document/api/297/131106#TagInfo)
* [TrafficSignatureConfig](https://cloud.tencent.com/document/api/297/131106#TrafficSignatureConfig)



## T-Sec-DDoS防护(Anti-DDoS)(antiddos) 版本：2020-03-09



## AI Agent 安全网关(apis) 版本：2024-08-01

### 第 17 次发布

发布时间：2026-11-26 01:09:20

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAgentCredential](https://cloud.tencent.com/document/api/1627/129675)

	* 新增入参：InstanceID, Name, Type, Content

	* 新增出参：Data

* [DeleteAgentCredential](https://cloud.tencent.com/document/api/1627/129674)

	* 新增入参：InstanceID, ID

	* 新增出参：Data

* [DescribeAgentCredential](https://cloud.tencent.com/document/api/1627/129673)

	* 新增入参：InstanceID, ID

	* 新增出参：Data

* [DescribeAgentCredentials](https://cloud.tencent.com/document/api/1627/129672)

	* 新增入参：Limit, InstanceID, NotIDs, Status, Offset, Keyword, IDs, Type, Sort

	* 新增出参：Data

* [ModifyAgentCredential](https://cloud.tencent.com/document/api/1627/129671)

	* 新增入参：InstanceID, ID, Name, Type, Content

	* 新增出参：Data


新增数据结构：

* [DescribeAgentCredentialsResp](https://cloud.tencent.com/document/api/1627/129635#DescribeAgentCredentialsResp)
* [DescribeAgentCredentialsSortDTO](https://cloud.tencent.com/document/api/1627/129635#DescribeAgentCredentialsSortDTO)

修改数据结构：

* [McpSecurityRulesVO](https://cloud.tencent.com/document/api/1627/129635#McpSecurityRulesVO)

	* <font color="#dd0000">**修改成员**：</font>ID, Type, Name, Description, RiskLevel, VersionNumber, Status, Act, SupportActs, BodyType, IconType

* [PromptModerateConfigDTO](https://cloud.tencent.com/document/api/1627/129635#PromptModerateConfigDTO)

	* 新增成员：CheckTargets

* [ServiceVO](https://cloud.tencent.com/document/api/1627/129635#ServiceVO)

	* 新增成员：ServiceSecurityRules, ServiceSecurityRulesVO

* [TmsConfigDTO](https://cloud.tencent.com/document/api/1627/129635#TmsConfigDTO)

	* 新增成员：CheckTargets




## 应用性能监控(apm) 版本：2021-06-22

### 第 75 次发布

发布时间：2026-11-24 01:07:54

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateApmPrometheusRule](https://cloud.tencent.com/document/api/1463/125082)

	* 新增入参：AssociationId

* [DescribeApmPrometheusRule](https://cloud.tencent.com/document/api/1463/125078)

	* 新增入参：AssociationId

* [ModifyApmPrometheusRule](https://cloud.tencent.com/document/api/1463/125075)

	* 新增入参：AssociationId


修改数据结构：

* [ApmPrometheusRules](https://cloud.tencent.com/document/api/1463/64927#ApmPrometheusRules)

	* 新增成员：AssociationId




## 运维安全中心（堡垒机）(bh) 版本：2023-04-18

### 第 42 次发布

发布时间：2026-11-25 01:10:41

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ApproveTicket](https://cloud.tencent.com/document/api/1025/141317)
* [DescribeTickets](https://cloud.tencent.com/document/api/1025/141316)

新增数据结构：

* [Ticket](https://cloud.tencent.com/document/api/1025/74416#Ticket)

### 第 41 次发布

发布时间：2026-11-24 01:10:03

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CheckLDAPConnection](https://cloud.tencent.com/document/api/1025/120145)

	* 新增入参：ResourceId

* [DescribeLDAPUnitSet](https://cloud.tencent.com/document/api/1025/120144)

	* 新增入参：ResourceId

* [ModifyLDAPSetting](https://cloud.tencent.com/document/api/1025/120143)

	* 新增入参：ResourceId


修改数据结构：

* [LoginSetting](https://cloud.tencent.com/document/api/1025/74416#LoginSetting)

	* 新增成员：EnableDeviceFingerprintVerify




## 应用云渲染(car) 版本：2022-01-10

### 第 12 次发布

发布时间：2026-11-24 01:13:41

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateMCPToken](https://cloud.tencent.com/document/api/1547/141104)

	* 新增入参：ExpireSeconds, TokenName, UserId

	* 新增出参：TokenId, Token

* [DescribeMCPTokens](https://cloud.tencent.com/document/api/1547/141103)

	* 新增入参：Offset, Limit, Filters

	* 新增出参：Tokens, TotalCount

* [RenewMCPToken](https://cloud.tencent.com/document/api/1547/141102)

	* 新增入参：TokenId, ExpireSeconds


新增数据结构：

* [Filter](https://cloud.tencent.com/document/api/1547/141275#Filter)
* [MCPTokenInfo](https://cloud.tencent.com/document/api/1547/141275#MCPTokenInfo)



## 云联络中心(ccc) 版本：2020-02-10

### 第 137 次发布

发布时间：2026-11-30 01:27:31

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAutoCalloutTask](https://cloud.tencent.com/document/api/679/69194)

	* 新增入参：HolidaySetting


新增数据结构：

* [DateRange](https://cloud.tencent.com/document/api/679/47715#DateRange)
* [HolidaySetting](https://cloud.tencent.com/document/api/679/47715#HolidaySetting)



## 云数据库 MySQL(cdb) 版本：2017-03-20

### 第 239 次发布

发布时间：2026-12-02 01:15:21

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateCloneInstance](https://cloud.tencent.com/document/api/236/50424)

	* 新增入参：SemiSyncAutoDegrade

* [CreateDBInstance](https://cloud.tencent.com/document/api/236/15871)

	* 新增入参：SemiSyncAutoDegrade

* [CreateDBInstanceHour](https://cloud.tencent.com/document/api/236/15865)

	* 新增入参：SemiSyncAutoDegrade

* [DescribeDBFeatures](https://cloud.tencent.com/document/api/236/85925)

	* 新增出参：SemiSyncAuto

* [ModifyDBInstanceModes](https://cloud.tencent.com/document/api/236/123856)

	* 新增入参：SemiSyncAutoDegrade

* [UpgradeDBInstance](https://cloud.tencent.com/document/api/236/15876)

	* 新增入参：SemiSyncAutoDegrade


### 第 238 次发布

发布时间：2026-11-27 01:17:43

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeCageList](https://cloud.tencent.com/document/api/236/141408)

新增数据结构：

* [CageInfoItem](https://cloud.tencent.com/document/api/236/15878#CageInfoItem)

修改数据结构：

* [InstanceInfo](https://cloud.tencent.com/document/api/236/15878#InstanceInfo)

	* 新增成员：CageId




## 腾讯云数据仓库 TCHouse-D(cdwdoris) 版本：2021-12-28

### 第 69 次发布

发布时间：2026-11-23 01:19:09

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateInstanceNew](https://cloud.tencent.com/document/api/1387/102611)

	* 新增入参：CacheDiskType

* [DeleteWorkloadGroup](https://cloud.tencent.com/document/api/1387/109439)

	* 新增入参：ComputeGroup

* [DescribeWorkloadGroup](https://cloud.tencent.com/document/api/1387/109437)

	* 新增出参：NeedPodRebuild

* [ModifyWorkloadGroupStatus](https://cloud.tencent.com/document/api/1387/109430)

	* 新增入参：RestartType


修改数据结构：

* [WorkloadGroupConfig](https://cloud.tencent.com/document/api/1387/102385#WorkloadGroupConfig)

	* 新增成员：ComputeGroup




## 腾讯云数据仓库TCHouse-P(cdwpg) 版本：2020-12-30

### 第 18 次发布

发布时间：2026-11-25 01:19:18

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeInstanceState](https://cloud.tencent.com/document/api/878/100160)

	* 新增出参：RecoveryState


修改数据结构：

* [InstanceStateItem](https://cloud.tencent.com/document/api/878/98895#InstanceStateItem)

	* 新增成员：RecoveryState




## 专属可用区(cdz) 版本：2022-11-23

### 第 4 次发布

发布时间：2026-11-25 01:19:33

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeUserAvailableCloudDedicatedZones](https://cloud.tencent.com/document/api/1629/141318)

新增数据结构：

* [CloudDedicatedZone](https://cloud.tencent.com/document/api/1629/108683#CloudDedicatedZone)



## 文件存储(cfs) 版本：2019-07-19

### 第 62 次发布

发布时间：2026-12-01 01:21:57

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [BindAccessCert](https://cloud.tencent.com/document/api/582/141591)
* [DeleteAccessCert](https://cloud.tencent.com/document/api/582/141590)
* [DescribeAccessCerts](https://cloud.tencent.com/document/api/582/141589)
* [DownloadAccessCert](https://cloud.tencent.com/document/api/582/141588)
* [UnbindAccessCert](https://cloud.tencent.com/document/api/582/141587)
* [UpdateAccessCert](https://cloud.tencent.com/document/api/582/141586)

修改接口：

* [CreateCfsFileSystem](https://cloud.tencent.com/document/api/582/38174)

	* 新增入参：KmsKeyId


新增数据结构：

* [CFSCertBindFileSystems](https://cloud.tencent.com/document/api/582/38175#CFSCertBindFileSystems)
* [CFSCerts](https://cloud.tencent.com/document/api/582/38175#CFSCerts)



## 云防火墙(cfw) 版本：2019-09-04

### 第 122 次发布

发布时间：2026-11-27 01:22:51

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ModifyEnterpriseSecurityDispatchStatus](https://cloud.tencent.com/document/api/1132/86969)

	* 新增入参：BindFallbackOnce




## 负载均衡(clb) 版本：2018-03-17

### 第 177 次发布

发布时间：2026-12-01 01:26:13

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeUpperModels](https://cloud.tencent.com/document/api/214/133672)

	* 新增入参：ConnectionType, IntranetSite

* [TestModelInputModalities](https://cloud.tencent.com/document/api/214/133666)

	* 新增入参：ConnectionType, IntranetSite

* [TestServiceProviderConnection](https://cloud.tencent.com/document/api/214/133665)

	* 新增入参：ConnectionType, IntranetSite


修改数据结构：

* [ModelKeyInfoItem](https://cloud.tencent.com/document/api/214/30694#ModelKeyInfoItem)

	* 新增成员：ConnectionType, IntranetSite


### 第 176 次发布

发布时间：2026-11-30 01:46:43

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ChatCompletions](https://cloud.tencent.com/document/api/214/133663)

	* 新增出参：ChatResponseAudio


### 第 175 次发布

发布时间：2026-11-27 01:26:01

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateModelRouter](https://cloud.tencent.com/document/api/214/133217)

	* 新增入参：RealtimeConfig


新增数据结构：

* [RealtimeConfig](https://cloud.tencent.com/document/api/214/30694#RealtimeConfig)
* [RealtimeRoutingStrategyArgs](https://cloud.tencent.com/document/api/214/30694#RealtimeRoutingStrategyArgs)

修改数据结构：

* [Coefficient](https://cloud.tencent.com/document/api/214/30694#Coefficient)

	* 新增成员：InputAudioTokenCoefficient, InputCachedAudioTokenCoefficient, InputImageTokenCoefficient, InputCachedImageTokenCoefficient, OutputAudioTokenCoefficient




## 云原生智能网关(cngw) 版本：2023-04-18

### 第 16 次发布

发布时间：2026-11-23 01:28:00

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeAIGWLLMModelAPIIPRestriction](https://cloud.tencent.com/document/api/1826/141190)
* [ModifyAIGWLLMModelAPIIPRestriction](https://cloud.tencent.com/document/api/1826/141189)

新增数据结构：

* [AIGWLLMIPRestrictionResult](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMIPRestrictionResult)



## 云安全中心(csip) 版本：2022-11-21

### 第 121 次发布

发布时间：2026-12-02 01:28:09

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeEdrAlertCountForAsset](https://cloud.tencent.com/document/api/664/135947)

	* 新增入参：ResponseMode


修改数据结构：

* [AIAgentCredentialLocation](https://cloud.tencent.com/document/api/664/90825#AIAgentCredentialLocation)

	* 新增成员：InstanceName

* [HostAutoScaleConfig](https://cloud.tencent.com/document/api/664/90825#HostAutoScaleConfig)

	* 新增成员：Mode


### 第 120 次发布

发布时间：2026-11-30 20:58:58

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeCWPMachineApps](https://cloud.tencent.com/document/api/664/141581)
* [DescribeCWPMachineCoreModules](https://cloud.tencent.com/document/api/664/141580)
* [DescribeCWPMachineDatabases](https://cloud.tencent.com/document/api/664/141579)
* [DescribeCWPMachineEnvs](https://cloud.tencent.com/document/api/664/141578)
* [DescribeCWPMachineInitServices](https://cloud.tencent.com/document/api/664/141577)
* [DescribeCWPMachineJars](https://cloud.tencent.com/document/api/664/141576)
* [DescribeCWPMachinePlanTasks](https://cloud.tencent.com/document/api/664/141575)
* [DescribeCWPMachinePorts](https://cloud.tencent.com/document/api/664/141574)
* [DescribeCWPMachineProcess](https://cloud.tencent.com/document/api/664/141573)
* [DescribeCWPMachineSystemPkgs](https://cloud.tencent.com/document/api/664/141572)
* [DescribeCWPMachineSystems](https://cloud.tencent.com/document/api/664/141571)
* [DescribeCWPMachineUsers](https://cloud.tencent.com/document/api/664/141570)
* [DescribeCWPMachineVersionStatistics](https://cloud.tencent.com/document/api/664/141569)
* [DescribeCWPMachineWebApps](https://cloud.tencent.com/document/api/664/141568)
* [DescribeCWPMachineWebFrames](https://cloud.tencent.com/document/api/664/141567)
* [DescribeCWPMachineWebLocations](https://cloud.tencent.com/document/api/664/141566)
* [DescribeCWPMachineWebServices](https://cloud.tencent.com/document/api/664/141565)
* [DescribeVulFixRecommendList](https://cloud.tencent.com/document/api/664/141556)

修改接口：

* [ModifyEDRRule](https://cloud.tencent.com/document/api/664/133466)

	* 新增入参：ContainerEscapeRules, MemShellScanRule, RaspAllowRule, ContainerNodeInstanceIDsWithAppId, SuperNodeUniqueIDsWithAppId


新增数据结构：

* [MachineApp](https://cloud.tencent.com/document/api/664/90825#MachineApp)
* [MachineBaseInfo](https://cloud.tencent.com/document/api/664/90825#MachineBaseInfo)
* [MachineCoreModule](https://cloud.tencent.com/document/api/664/90825#MachineCoreModule)
* [MachineDatabase](https://cloud.tencent.com/document/api/664/90825#MachineDatabase)
* [MachineEnv](https://cloud.tencent.com/document/api/664/90825#MachineEnv)
* [MachineInitService](https://cloud.tencent.com/document/api/664/90825#MachineInitService)
* [MachineJar](https://cloud.tencent.com/document/api/664/90825#MachineJar)
* [MachinePlanTask](https://cloud.tencent.com/document/api/664/90825#MachinePlanTask)
* [MachinePort](https://cloud.tencent.com/document/api/664/90825#MachinePort)
* [MachineProcess](https://cloud.tencent.com/document/api/664/90825#MachineProcess)
* [MachineSystem](https://cloud.tencent.com/document/api/664/90825#MachineSystem)
* [MachineSystemPkg](https://cloud.tencent.com/document/api/664/90825#MachineSystemPkg)
* [MachineUser](https://cloud.tencent.com/document/api/664/90825#MachineUser)
* [MachineWebApp](https://cloud.tencent.com/document/api/664/90825#MachineWebApp)
* [MachineWebFrame](https://cloud.tencent.com/document/api/664/90825#MachineWebFrame)
* [MachineWebLocation](https://cloud.tencent.com/document/api/664/90825#MachineWebLocation)
* [MachineWebService](https://cloud.tencent.com/document/api/664/90825#MachineWebService)
* [RuleContentContainerEscape](https://cloud.tencent.com/document/api/664/90825#RuleContentContainerEscape)
* [RuleContentMemShellScan](https://cloud.tencent.com/document/api/664/90825#RuleContentMemShellScan)
* [RuleContentRaspAllow](https://cloud.tencent.com/document/api/664/90825#RuleContentRaspAllow)
* [SuperNodeWithAppIdItem](https://cloud.tencent.com/document/api/664/90825#SuperNodeWithAppIdItem)
* [VulFixRecommendItem](https://cloud.tencent.com/document/api/664/90825#VulFixRecommendItem)

修改数据结构：

* [ConditionMatch](https://cloud.tencent.com/document/api/664/90825#ConditionMatch)

	* 新增成员：NodeIDMatchString, NodeNameMatchString

* [EDRRule](https://cloud.tencent.com/document/api/664/90825#EDRRule)

	* 新增成员：ContainerEscapeRules, MemShellScanRule, RaspAllowRule, ContainerNodeInstanceIDs, SuperNodeUniqueIDs

* [EdrAlertDetail](https://cloud.tencent.com/document/api/664/90825#EdrAlertDetail)

	* 新增成员：RaspAttackType, MemshellTypeName




## 暴露面管理服务(ctem) 版本：2023-11-28

### 第 25 次发布

发布时间：2026-12-01 01:39:24

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [DisplayApiSec](https://cloud.tencent.com/document/api/1755/120320#DisplayApiSec)

	* 新增成员：LastCheckTime




## 主机安全(cwp) 版本：2018-02-28

### 第 173 次发布

发布时间：2026-12-02 01:36:04

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [BruteAttackInfo](https://cloud.tencent.com/document/api/296/19867#BruteAttackInfo)

	* 新增成员：MachineType

* [HostLoginList](https://cloud.tencent.com/document/api/296/19867#HostLoginList)

	* 新增成员：MachineType




## TDSQL-C MySQL 版(cynosdb) 版本：2019-01-07

### 第 205 次发布

发布时间：2026-11-26 01:43:19

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateProxy](https://cloud.tencent.com/document/api/1003/94134)

	* 新增入参：ProxyVersion

* [DescribeSupportProxyVersion](https://cloud.tencent.com/document/api/1003/94260)

	* 新增入参：Zone, DbVersion, CynosVersion, StorageVersion

	* <font color="#dd0000">**修改入参**：</font>ClusterId

* [IsolateCluster](https://cloud.tencent.com/document/api/1003/48082)

	* 新增入参：ImmediateRecycleRo

* [IsolateInstance](https://cloud.tencent.com/document/api/1003/48081)

	* 新增入参：ImmediateRecycleRo


修改数据结构：

* [ProxyConfig](https://cloud.tencent.com/document/api/1003/48097#ProxyConfig)

	* 新增成员：ProxyVersion

* [UserHostPrivilege](https://cloud.tencent.com/document/api/1003/48097#UserHostPrivilege)

	* 新增成员：PrivilegeList




## 大数据智能体工作台DataBuddy(databuddy) 版本：2026-07-15

### 第 22 次发布

发布时间：2026-12-02 01:43:31

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DeleteSemanticModel](https://cloud.tencent.com/document/api/1835/141632)
* [DisableSemanticModel](https://cloud.tencent.com/document/api/1835/141631)
* [EnableSemanticModel](https://cloud.tencent.com/document/api/1835/141630)
* [ExportSemanticModel](https://cloud.tencent.com/document/api/1835/141629)
* [GetSemanticModel](https://cloud.tencent.com/document/api/1835/141628)
* [ListSemanticModels](https://cloud.tencent.com/document/api/1835/141627)

新增数据结构：

* [ColVO](https://cloud.tencent.com/document/api/1835/138006#ColVO)
* [DictItemVO](https://cloud.tencent.com/document/api/1835/138006#DictItemVO)
* [DimensionSourceVO](https://cloud.tencent.com/document/api/1835/138006#DimensionSourceVO)
* [DimensionTypeParamVO](https://cloud.tencent.com/document/api/1835/138006#DimensionTypeParamVO)
* [EdgeRelationVO](https://cloud.tencent.com/document/api/1835/138006#EdgeRelationVO)
* [EdgeVO](https://cloud.tencent.com/document/api/1835/138006#EdgeVO)
* [ExportYamlRsp](https://cloud.tencent.com/document/api/1835/138006#ExportYamlRsp)
* [ExpressionVO](https://cloud.tencent.com/document/api/1835/138006#ExpressionVO)
* [GetSemanticModelRsp](https://cloud.tencent.com/document/api/1835/138006#GetSemanticModelRsp)
* [ListSemanticModelsRsp](https://cloud.tencent.com/document/api/1835/138006#ListSemanticModelsRsp)
* [NodeDataVO](https://cloud.tencent.com/document/api/1835/138006#NodeDataVO)
* [NodeTreeVO](https://cloud.tencent.com/document/api/1835/138006#NodeTreeVO)
* [NodeVO](https://cloud.tencent.com/document/api/1835/138006#NodeVO)
* [OffsetWindowVO](https://cloud.tencent.com/document/api/1835/138006#OffsetWindowVO)
* [SemanticModelVO](https://cloud.tencent.com/document/api/1835/138006#SemanticModelVO)
* [SemanticSkippedOfflineItem](https://cloud.tencent.com/document/api/1835/138006#SemanticSkippedOfflineItem)
* [SimpleDimensionVO](https://cloud.tencent.com/document/api/1835/138006#SimpleDimensionVO)
* [SimpleLogicalViewVO](https://cloud.tencent.com/document/api/1835/138006#SimpleLogicalViewVO)
* [SimpleMetricVO](https://cloud.tencent.com/document/api/1835/138006#SimpleMetricVO)
* [SourceVO](https://cloud.tencent.com/document/api/1835/138006#SourceVO)
* [TagRefVO](https://cloud.tencent.com/document/api/1835/138006#TagRefVO)
* [YamlDetail](https://cloud.tencent.com/document/api/1835/138006#YamlDetail)
* [YamlOpRsp](https://cloud.tencent.com/document/api/1835/138006#YamlOpRsp)
* [YamlSummary](https://cloud.tencent.com/document/api/1835/138006#YamlSummary)

### 第 21 次发布

发布时间：2026-12-01 01:48:29

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAnalysisSpace](https://cloud.tencent.com/document/api/1835/141511)

	* 新增入参：AsyncPrepare, ReportStyle

* [UpdateAnalysisSpace](https://cloud.tencent.com/document/api/1835/141504)

	* 新增入参：ReportStyle


新增数据结构：

* [AnalysisAgentHealth](https://cloud.tencent.com/document/api/1835/138006#AnalysisAgentHealth)

修改数据结构：

* [AnalysisSpaceListItem](https://cloud.tencent.com/document/api/1835/138006#AnalysisSpaceListItem)

	* 新增成员：Health, PrepareStatus, PrepareError

* [CreateAnalysisSpaceRsp](https://cloud.tencent.com/document/api/1835/138006#CreateAnalysisSpaceRsp)

	* 新增成员：PrepareStatus


### 第 20 次发布

发布时间：2026-11-30 02:18:50

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [BatchAttachAssetTag](https://cloud.tencent.com/document/api/1835/141502)
* [CreateAnalysisSpace](https://cloud.tencent.com/document/api/1835/141511)
* [CreateQuery](https://cloud.tencent.com/document/api/1835/141488)
* [CreateScheduledTask](https://cloud.tencent.com/document/api/1835/141510)
* [CreateTags](https://cloud.tencent.com/document/api/1835/141501)
* [DeleteAnalysisSpace](https://cloud.tencent.com/document/api/1835/141509)
* [DeleteCompute](https://cloud.tencent.com/document/api/1835/141478)
* [DeleteQuery](https://cloud.tencent.com/document/api/1835/141487)
* [DeleteScheduledTask](https://cloud.tencent.com/document/api/1835/141508)
* [DeleteTags](https://cloud.tencent.com/document/api/1835/141500)
* [GetAnalysisSpace](https://cloud.tencent.com/document/api/1835/141507)
* [GetAssetTags](https://cloud.tencent.com/document/api/1835/141499)
* [GetQuery](https://cloud.tencent.com/document/api/1835/141486)
* [GetQueryRun](https://cloud.tencent.com/document/api/1835/141485)
* [GetTags](https://cloud.tencent.com/document/api/1835/141498)
* [GrantEntityPermission](https://cloud.tencent.com/document/api/1835/141495)
* [ListAnalysisSpaces](https://cloud.tencent.com/document/api/1835/141506)
* [ListEntityPermissionScopes](https://cloud.tencent.com/document/api/1835/141494)
* [ListEntityPermissions](https://cloud.tencent.com/document/api/1835/141493)
* [ListEntityTypeMetas](https://cloud.tencent.com/document/api/1835/141492)
* [ListQueries](https://cloud.tencent.com/document/api/1835/141484)
* [ListQueryRuns](https://cloud.tencent.com/document/api/1835/141483)
* [ListReleasedQueries](https://cloud.tencent.com/document/api/1835/141482)
* [ListScheduledTaskLogs](https://cloud.tencent.com/document/api/1835/141505)
* [ListTags](https://cloud.tencent.com/document/api/1835/141497)
* [PublishQuery](https://cloud.tencent.com/document/api/1835/141481)
* [RevokeEntityPermission](https://cloud.tencent.com/document/api/1835/141491)
* [UpdateAnalysisSpace](https://cloud.tencent.com/document/api/1835/141504)
* [UpdateEntityPermission](https://cloud.tencent.com/document/api/1835/141490)
* [UpdateQuery](https://cloud.tencent.com/document/api/1835/141480)
* [UpdateScheduledTask](https://cloud.tencent.com/document/api/1835/141503)
* [UpdateTags](https://cloud.tencent.com/document/api/1835/141496)

修改接口：

* [CreateCatalog](https://cloud.tencent.com/document/api/1835/139028)

	* 新增入参：AutoCollectConfig


新增数据结构：

* [AnalysisSpaceListItem](https://cloud.tencent.com/document/api/1835/138006#AnalysisSpaceListItem)
* [AnalysisSpacePermissionInfo](https://cloud.tencent.com/document/api/1835/138006#AnalysisSpacePermissionInfo)
* [AnalysisSpaceResourceItem](https://cloud.tencent.com/document/api/1835/138006#AnalysisSpaceResourceItem)
* [AssetFieldTagInfo](https://cloud.tencent.com/document/api/1835/138006#AssetFieldTagInfo)
* [AssetItem](https://cloud.tencent.com/document/api/1835/138006#AssetItem)
* [AssetTagInfo](https://cloud.tencent.com/document/api/1835/138006#AssetTagInfo)
* [AssetTagsResult](https://cloud.tencent.com/document/api/1835/138006#AssetTagsResult)
* [AttachAssetTagItem](https://cloud.tencent.com/document/api/1835/138006#AttachAssetTagItem)
* [AttachAssetTagResult](https://cloud.tencent.com/document/api/1835/138006#AttachAssetTagResult)
* [AttachTagInfo](https://cloud.tencent.com/document/api/1835/138006#AttachTagInfo)
* [BatchAttachAssetTagRsp](https://cloud.tencent.com/document/api/1835/138006#BatchAttachAssetTagRsp)
* [CatalogAutoCollectConfig](https://cloud.tencent.com/document/api/1835/138006#CatalogAutoCollectConfig)
* [CreateAnalysisSpaceRsp](https://cloud.tencent.com/document/api/1835/138006#CreateAnalysisSpaceRsp)
* [CreateScheduledTaskRsp](https://cloud.tencent.com/document/api/1835/138006#CreateScheduledTaskRsp)
* [CreateTagInfo](https://cloud.tencent.com/document/api/1835/138006#CreateTagInfo)
* [CreateTagResultItem](https://cloud.tencent.com/document/api/1835/138006#CreateTagResultItem)
* [CreateTagValueInfo](https://cloud.tencent.com/document/api/1835/138006#CreateTagValueInfo)
* [CreateTagValueResultItem](https://cloud.tencent.com/document/api/1835/138006#CreateTagValueResultItem)
* [CreateTagsRsp](https://cloud.tencent.com/document/api/1835/138006#CreateTagsRsp)
* [DeleteAnalysisSpaceRsp](https://cloud.tencent.com/document/api/1835/138006#DeleteAnalysisSpaceRsp)
* [DeleteComputeRsp](https://cloud.tencent.com/document/api/1835/138006#DeleteComputeRsp)
* [DeleteQueryRsp](https://cloud.tencent.com/document/api/1835/138006#DeleteQueryRsp)
* [DeleteScheduledTaskRsp](https://cloud.tencent.com/document/api/1835/138006#DeleteScheduledTaskRsp)
* [DeleteTagsRsp](https://cloud.tencent.com/document/api/1835/138006#DeleteTagsRsp)
* [EntityTypeMeta](https://cloud.tencent.com/document/api/1835/138006#EntityTypeMeta)
* [GetAnalysisSpaceRsp](https://cloud.tencent.com/document/api/1835/138006#GetAnalysisSpaceRsp)
* [GetAssetTagsRsp](https://cloud.tencent.com/document/api/1835/138006#GetAssetTagsRsp)
* [GetQueryRunRsp](https://cloud.tencent.com/document/api/1835/138006#GetQueryRunRsp)
* [GetTagsRsp](https://cloud.tencent.com/document/api/1835/138006#GetTagsRsp)
* [GrantEntityPermissionRsp](https://cloud.tencent.com/document/api/1835/138006#GrantEntityPermissionRsp)
* [ListAnalysisSpacesRsp](https://cloud.tencent.com/document/api/1835/138006#ListAnalysisSpacesRsp)
* [ListEntityPermissionScopesRsp](https://cloud.tencent.com/document/api/1835/138006#ListEntityPermissionScopesRsp)
* [ListEntityPermissionsRsp](https://cloud.tencent.com/document/api/1835/138006#ListEntityPermissionsRsp)
* [ListEntityTypeMetasRsp](https://cloud.tencent.com/document/api/1835/138006#ListEntityTypeMetasRsp)
* [ListQueriesRsp](https://cloud.tencent.com/document/api/1835/138006#ListQueriesRsp)
* [ListQueryRunsRsp](https://cloud.tencent.com/document/api/1835/138006#ListQueryRunsRsp)
* [ListReleasedQueriesRsp](https://cloud.tencent.com/document/api/1835/138006#ListReleasedQueriesRsp)
* [ListTagsRsp](https://cloud.tencent.com/document/api/1835/138006#ListTagsRsp)
* [MetaCollectTriggerConfig](https://cloud.tencent.com/document/api/1835/138006#MetaCollectTriggerConfig)
* [PermissionFailItem](https://cloud.tencent.com/document/api/1835/138006#PermissionFailItem)
* [PermissionGrant](https://cloud.tencent.com/document/api/1835/138006#PermissionGrant)
* [PermissionGrantItem](https://cloud.tencent.com/document/api/1835/138006#PermissionGrantItem)
* [PublishQueryRsp](https://cloud.tencent.com/document/api/1835/138006#PublishQueryRsp)
* [QueryBrief](https://cloud.tencent.com/document/api/1835/138006#QueryBrief)
* [QueryConfig](https://cloud.tencent.com/document/api/1835/138006#QueryConfig)
* [QueryResultColumn](https://cloud.tencent.com/document/api/1835/138006#QueryResultColumn)
* [QueryRsp](https://cloud.tencent.com/document/api/1835/138006#QueryRsp)
* [QueryRun](https://cloud.tencent.com/document/api/1835/138006#QueryRun)
* [QueryRunExecution](https://cloud.tencent.com/document/api/1835/138006#QueryRunExecution)
* [QueryStorage](https://cloud.tencent.com/document/api/1835/138006#QueryStorage)
* [ReleasedQuery](https://cloud.tencent.com/document/api/1835/138006#ReleasedQuery)
* [RevokeEntityPermissionRsp](https://cloud.tencent.com/document/api/1835/138006#RevokeEntityPermissionRsp)
* [ScheduledTaskFile](https://cloud.tencent.com/document/api/1835/138006#ScheduledTaskFile)
* [TagIdRelation](https://cloud.tencent.com/document/api/1835/138006#TagIdRelation)
* [TagInfoResult](https://cloud.tencent.com/document/api/1835/138006#TagInfoResult)
* [TagItem](https://cloud.tencent.com/document/api/1835/138006#TagItem)
* [TagMaskPolicyBrief](https://cloud.tencent.com/document/api/1835/138006#TagMaskPolicyBrief)
* [TagValueItem](https://cloud.tencent.com/document/api/1835/138006#TagValueItem)
* [TagValueQueryItem](https://cloud.tencent.com/document/api/1835/138006#TagValueQueryItem)
* [TagValueResultItem](https://cloud.tencent.com/document/api/1835/138006#TagValueResultItem)
* [UpdateAnalysisSpaceRsp](https://cloud.tencent.com/document/api/1835/138006#UpdateAnalysisSpaceRsp)
* [UpdateEntityPermissionRsp](https://cloud.tencent.com/document/api/1835/138006#UpdateEntityPermissionRsp)
* [UpdatePolicyAttaching](https://cloud.tencent.com/document/api/1835/138006#UpdatePolicyAttaching)
* [UpdateScheduledTaskRsp](https://cloud.tencent.com/document/api/1835/138006#UpdateScheduledTaskRsp)
* [UpdateSecurityTypes](https://cloud.tencent.com/document/api/1835/138006#UpdateSecurityTypes)
* [UpdateTagInfo](https://cloud.tencent.com/document/api/1835/138006#UpdateTagInfo)
* [UpdateTagValueInfo](https://cloud.tencent.com/document/api/1835/138006#UpdateTagValueInfo)
* [UpdateTagsRsp](https://cloud.tencent.com/document/api/1835/138006#UpdateTagsRsp)

修改数据结构：

* [CreateCatalogRsp](https://cloud.tencent.com/document/api/1835/138006#CreateCatalogRsp)

	* 新增成员：MetaCollectTaskConfigured




## DNSPod(dnspod) 版本：2021-03-23

### 第 55 次发布

发布时间：2026-12-02 01:51:05

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateSubdomainValidateTXTValue](https://cloud.tencent.com/document/api/1427/113012)

	* 新增出参：ExpireTime




## 数据安全治理中心(dsgc) 版本：2019-07-23

### 第 36 次发布

发布时间：2026-11-24 02:00:41

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeDSPACategories](https://cloud.tencent.com/document/api/1087/97224)

	* 新增入参：Filters, Keyword




## 弹性 MapReduce(emr) 版本：2019-01-03

### 第 164 次发布

发布时间：2026-12-01 02:02:07

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [AddNodeResourceConfig](https://cloud.tencent.com/document/api/589/115194)

	* 新增入参：NodeType

* [InquiryPriceScaleOutInstance](https://cloud.tencent.com/document/api/589/34265)

	* 新增入参：NodeType


### 第 163 次发布

发布时间：2026-11-30 02:47:12

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [AddShellScriptTask](https://cloud.tencent.com/document/api/589/141512)

修改接口：

* [DescribeNodeDataDisks](https://cloud.tencent.com/document/api/589/115191)

	* 新增出参：ExtraPerformanceRange

* [DescribeNodeResourceConfigFast](https://cloud.tencent.com/document/api/589/115195)

	* 新增入参：NodeType

* [DescribeNodeSpec](https://cloud.tencent.com/document/api/589/120504)

	* 新增入参：NativeNodeType

* [ScaleOutInstance](https://cloud.tencent.com/document/api/589/34264)

	* 新增入参：NodeType

* [TerminateClusterNodes](https://cloud.tencent.com/document/api/589/90010)

	* 新增入参：PreScaleInScriptConfig


新增数据结构：

* [PreScaleInScriptConfig](https://cloud.tencent.com/document/api/589/33981#PreScaleInScriptConfig)

修改数据结构：

* [ComputeResourceAdvanceParams](https://cloud.tencent.com/document/api/589/33981#ComputeResourceAdvanceParams)

	* 新增成员：PublicKeyId

* [NodeHardwareInfo](https://cloud.tencent.com/document/api/589/33981#NodeHardwareInfo)

	* 新增成员：NodeType, ImageId, ImageName, GpuDriverVersion, CUDAVersion, CUDNNVersion, InstanceType, AgentInstalled


### 第 162 次发布

发布时间：2026-11-23 01:54:51

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateSLInstance](https://cloud.tencent.com/document/api/589/110872)

	* 新增入参：EnablePublicIP, SecurityGroupIds, TerminateProtection




## Elasticsearch Service(es) 版本：2025-01-01



## Elasticsearch Service(es) 版本：2018-04-16

### 第 115 次发布

发布时间：2026-11-27 01:52:20

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [SearchServerlessSpaceData](https://cloud.tencent.com/document/api/845/141409)

### 第 114 次发布

发布时间：2026-11-24 02:10:17

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateInstance](https://cloud.tencent.com/document/api/845/30633)

	* 新增入参：EnableLvm


修改数据结构：

* [InstanceInfo](https://cloud.tencent.com/document/api/845/30634#InstanceInfo)

	* 新增成员：LvmStatus, LvmSwitchFlowId




## 人脸核身(faceid) 版本：2018-03-01

### 第 94 次发布

发布时间：2026-11-26 02:06:27

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [GetAttackDetail](https://cloud.tencent.com/document/api/1007/141365)

新增数据结构：

* [AttackRegion](https://cloud.tencent.com/document/api/1007/41958#AttackRegion)
* [Point](https://cloud.tencent.com/document/api/1007/41958#Point)



## 全球加速(ga2) 版本：2025-01-15

### 第 16 次发布

发布时间：2026-11-25 01:54:36

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AcceleratorAreas](https://cloud.tencent.com/document/api/1817/130045#AcceleratorAreas)

	* 新增成员：AccelerateRegionName




## 云游戏(gs) 版本：2019-11-18

### 第 70 次发布

发布时间：2026-11-25 01:56:30

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AndroidInstance](https://cloud.tencent.com/document/api/1162/40743#AndroidInstance)

	* 新增成员：DPI, FPS




## iOA 零信任安全管理系统(ioa) 版本：2022-06-01

### 第 50 次发布

发布时间：2026-11-24 02:29:00

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeDeviceSecurityInfo](https://cloud.tencent.com/document/api/1092/138821)

	* 新增入参：DomainInstanceId




## 物联网开发平台(iotexplorer) 版本：2019-04-23

### 第 169 次发布

发布时间：2026-12-01 02:14:19

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateTopicRule](https://cloud.tencent.com/document/api/1081/50233)

	* 新增入参：InstanceId

* [GetTopicRuleList](https://cloud.tencent.com/document/api/1081/50228)

	* 新增入参：InstanceId

* [SearchTopicRule](https://cloud.tencent.com/document/api/1081/50226)

	* 新增入参：InstanceId


修改数据结构：

* [TopicRule](https://cloud.tencent.com/document/api/1081/34988#TopicRule)

	* 新增成员：InstanceId

* [TopicRuleInfo](https://cloud.tencent.com/document/api/1081/34988#TopicRuleInfo)

	* 新增成员：InstanceId




## 密钥管理系统(kms) 版本：2019-01-18

### 第 34 次发布

发布时间：2026-11-27 02:08:14

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [GetServiceStatus](https://cloud.tencent.com/document/api/573/34417)

	* 新增出参：CmkExtPackCount


### 第 33 次发布

发布时间：2026-11-26 02:22:05

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ExclusiveHSM](https://cloud.tencent.com/document/api/573/34431#ExclusiveHSM)

	* 新增成员：CmkUserCount, CmkLimit




## 云直播CSS(live) 版本：2018-08-01

### 第 198 次发布

发布时间：2026-12-01 02:24:02

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateAvatarRealtimeSession](https://cloud.tencent.com/document/api/267/141597)
* [DescribeAvatarRealtimeSession](https://cloud.tencent.com/document/api/267/141596)
* [InterruptAvatarRealtime](https://cloud.tencent.com/document/api/267/141595)
* [SendAvatarRealtimeText](https://cloud.tencent.com/document/api/267/141594)
* [StopAvatarRealtimeSession](https://cloud.tencent.com/document/api/267/141593)
* [SwitchAvatarRealtimePrompt](https://cloud.tencent.com/document/api/267/141592)

新增数据结构：

* [LiveAvatarMaterials](https://cloud.tencent.com/document/api/267/20474#LiveAvatarMaterials)

### 第 197 次发布

发布时间：2026-11-30 03:34:53

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateCustomDictTemplate](https://cloud.tencent.com/document/api/267/141520)
* [CreateSubtitleTemplate](https://cloud.tencent.com/document/api/267/141519)
* [DescribeCustomDictTemplate](https://cloud.tencent.com/document/api/267/141518)
* [DescribeCustomDictTemplates](https://cloud.tencent.com/document/api/267/141517)
* [DescribeSubtitleTemplate](https://cloud.tencent.com/document/api/267/141516)
* [DescribeSubtitleTemplates](https://cloud.tencent.com/document/api/267/141515)
* [ModifyCustomDictTemplate](https://cloud.tencent.com/document/api/267/141514)
* [ModifySubtitleTemplate](https://cloud.tencent.com/document/api/267/141513)

新增数据结构：

* [HotWordsTemplate](https://cloud.tencent.com/document/api/267/20474#HotWordsTemplate)
* [SubtitleTemplate](https://cloud.tencent.com/document/api/267/20474#SubtitleTemplate)
* [TermPhrase](https://cloud.tencent.com/document/api/267/20474#TermPhrase)

### 第 196 次发布

发布时间：2026-11-27 02:10:11

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AvatarRoomInfo](https://cloud.tencent.com/document/api/267/20474#AvatarRoomInfo)

	* 新增成员：RoomType, AvatarAigcImageUrl


### 第 195 次发布

发布时间：2026-11-24 02:47:53

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [StartLiveSubtitle](https://cloud.tencent.com/document/api/267/141278)
* [StopLiveSubtitle](https://cloud.tencent.com/document/api/267/141277)



## Web 与 Agent 开发部署平台 Makers(makers) 版本：2026-11-13

### 第 4 次发布

发布时间：2026-12-01 02:26:50

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CancelDeployment](https://cloud.tencent.com/document/api/1847/141601)
* [CreateTenantToken](https://cloud.tencent.com/document/api/1847/141600)
* [DeleteTokens](https://cloud.tencent.com/document/api/1847/141599)
* [RevertDeployment](https://cloud.tencent.com/document/api/1847/141598)

修改接口：

* [CreateProject](https://cloud.tencent.com/document/api/1847/141000)

	* 新增入参：BuildMachine

* [ModifyProject](https://cloud.tencent.com/document/api/1847/140988)

	* 新增入参：BuildMachine


新增数据结构：

* [TenantTokenData](https://cloud.tencent.com/document/api/1847/141002#TenantTokenData)

### 第 3 次发布

发布时间：2026-11-26 02:27:52

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [BlockProject](https://cloud.tencent.com/document/api/1847/141366)

### 第 2 次发布

发布时间：2026-11-25 02:10:39

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [Project](https://cloud.tencent.com/document/api/1847/141002#Project)

	* 新增成员：BuildMachine




## 多网聚合加速(mna) 版本：2021-01-19

### 第 41 次发布

发布时间：2026-11-30 03:43:21

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [DeviceBaseInfo](https://cloud.tencent.com/document/api/1385/55846#DeviceBaseInfo)

	* 新增成员：AllowedClusterIds, AccessClustersSource

* [GatewayClusterInfo](https://cloud.tencent.com/document/api/1385/55846#GatewayClusterInfo)

	* 新增成员：ManualIsolated, Available

* [GroupInfo](https://cloud.tencent.com/document/api/1385/55846#GroupInfo)

	* 新增成员：AccessClustersConfigured, AllowedClusterIds




## 腾讯云可观测平台(monitor) 版本：2023-06-16



## 腾讯云可观测平台(monitor) 版本：2018-07-24

### 第 172 次发布

发布时间：2026-11-25 02:13:06

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [AddSubnetToManagedCluster](https://cloud.tencent.com/document/api/248/141319)



## 媒体处理(mps) 版本：2019-06-12

### 第 262 次发布

发布时间：2026-12-01 02:31:54

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ProcessImage](https://cloud.tencent.com/document/api/862/112896)

	* 新增入参：TaskNotifyConfig

* [SubmitHunyuan3DTask](https://cloud.tencent.com/document/api/862/137208)

	* 新增入参：ModelVersion


### 第 261 次发布

发布时间：2026-11-26 02:33:42

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AigcAudioReferenceAudioInfo](https://cloud.tencent.com/document/api/862/37615#AigcAudioReferenceAudioInfo)

	* 新增成员：ReferenceType


### 第 260 次发布

发布时间：2026-11-23 02:19:37

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [VoiceInfo](https://cloud.tencent.com/document/api/862/37615#VoiceInfo)

	* 新增成员：CreatedAt, UpdatedAt




## 消息队列 MQTT 版(mqtt) 版本：2024-05-16

### 第 37 次发布

发布时间：2026-11-23 02:21:55

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAuthorizationPolicy](https://cloud.tencent.com/document/api/1778/111079)

	* 新增入参：ResourceItems

* [ModifyAuthorizationPolicy](https://cloud.tencent.com/document/api/1778/111072)

	* 新增入参：ResourceItems


修改数据结构：

* [AuthorizationPolicyItem](https://cloud.tencent.com/document/api/1778/111031#AuthorizationPolicyItem)

	* 新增成员：ResourceItems




## 文字识别(ocr) 版本：2018-11-19

### 第 284 次发布

发布时间：2026-12-02 02:25:03

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [QuestionSplitOCR](https://cloud.tencent.com/document/api/866/115930)

	* 新增入参：AllowCrossColumn


### 第 283 次发布

发布时间：2026-11-23 02:23:38

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ResultList](https://cloud.tencent.com/document/api/866/33527#ResultList)

	* 新增成员：Confidence




## 集团账号管理(organization) 版本：2021-03-31

### 第 64 次发布

发布时间：2026-11-25 02:20:18

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeOrganization](https://cloud.tencent.com/document/api/850/67059)

	* 新增出参：MemberPermissionOptions, DefaultPayType


新增数据结构：

* [MemberPermissionOption](https://cloud.tencent.com/document/api/850/67060#MemberPermissionOption)



## 集团账号管理(organization) 版本：2018-12-25



## 风险识别 RCE(rce) 版本：2026-01-30

### 第 10 次发布

发布时间：2026-11-24 03:19:04

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [AssessRisk](https://cloud.tencent.com/document/api/1343/135880)

	* <font color="#dd0000">**修改入参**：</font>EventDetail

* [ReportEvent](https://cloud.tencent.com/document/api/1343/135879)

	* <font color="#dd0000">**修改入参**：</font>EventDetail


修改数据结构：

* [AddFriendEvent](https://cloud.tencent.com/document/api/1343/134560#AddFriendEvent)

	* 新增成员：Cust

* [ChatEvent](https://cloud.tencent.com/document/api/1343/134560#ChatEvent)

	* 新增成员：Cust

* [ModifyGuildEvent](https://cloud.tencent.com/document/api/1343/134560#ModifyGuildEvent)

	* 新增成员：Cust

* [ModifyRoleEvent](https://cloud.tencent.com/document/api/1343/134560#ModifyRoleEvent)

	* 新增成员：Cust




## 风险识别 RCE(rce) 版本：2025-04-25



## 风险识别 RCE(rce) 版本：2020-11-03



## 前端性能监控(rum) 版本：2021-06-22

### 第 58 次发布

发布时间：2026-12-02 02:30:54

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ExplorationEventItem](https://cloud.tencent.com/document/api/1464/61476#ExplorationEventItem)

	* 新增成员：Referrer


### 第 57 次发布

发布时间：2026-11-23 02:30:01

本次发布包含了以下内容：

改善已有的文档。

<font color="#dd0000">**删除接口**：</font>

* DescribeRumLogExportV2
* DescribeRumLogExportsV2

修改接口：

* [DescribeRumLogDetailsV2](https://cloud.tencent.com/document/api/1464/131625)

	* 新增入参：Offset, Context

	* 新增出参：Context, ListOver


修改数据结构：

* [Whitelist](https://cloud.tencent.com/document/api/1464/61476#Whitelist)

	* 新增成员：CreateDatetime




## 云开发 CloudBase(tcb) 版本：2018-06-08

### 第 184 次发布

发布时间：2026-12-01 02:50:24

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [UpdateFunctionConfiguration](https://cloud.tencent.com/document/api/876/137946)

	* <font color="#dd0000">**删除入参**：</font>EipConfig


### 第 183 次发布

发布时间：2026-11-30 04:30:15

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [VariableFieldRef](https://cloud.tencent.com/document/api/876/34822#VariableFieldRef)
* [VariableValueFrom](https://cloud.tencent.com/document/api/876/34822#VariableValueFrom)

修改数据结构：

* [Variable](https://cloud.tencent.com/document/api/876/34822#Variable)

	* 新增成员：ValueFrom


### 第 182 次发布

发布时间：2026-11-25 02:31:33

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreatePlatformEnv](https://cloud.tencent.com/document/api/876/138302)

	* 新增入参：PGConfig


新增数据结构：

* [PGConfig](https://cloud.tencent.com/document/api/876/34822#PGConfig)

### 第 181 次发布

发布时间：2026-11-24 03:35:44

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [GetFunction](https://cloud.tencent.com/document/api/876/137948)

	* 新增出参：Environment, ClsLogsetId, ClsTopicId, EipConfig

* [ModifyPGInstanceSpec](https://cloud.tencent.com/document/api/876/137349)

	* 新增入参：CpuCores


新增数据结构：

* [EipOutConfig](https://cloud.tencent.com/document/api/876/34822#EipOutConfig)
* [EnvironmentOut](https://cloud.tencent.com/document/api/876/34822#EnvironmentOut)



## 云托管 CloudBase Run(tcbr) 版本：2022-02-17

### 第 34 次发布

发布时间：2026-11-25 02:32:40

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeStableIP](https://cloud.tencent.com/document/api/1243/141320)

### 第 33 次发布

发布时间：2026-11-24 03:38:03

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeStableIPTask](https://cloud.tencent.com/document/api/1243/141279)



## 边缘安全加速平台(teo) 版本：2022-09-01

### 第 177 次发布

发布时间：2026-11-30 04:46:31

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [InferenceHealthCheckConfig](https://cloud.tencent.com/document/api/1552/80721#InferenceHealthCheckConfig)
* [InferenceProbe](https://cloud.tencent.com/document/api/1552/80721#InferenceProbe)
* [InferenceProbeGRPCConfig](https://cloud.tencent.com/document/api/1552/80721#InferenceProbeGRPCConfig)
* [InferenceProbeHTTPGetConfig](https://cloud.tencent.com/document/api/1552/80721#InferenceProbeHTTPGetConfig)
* [InferenceProbeTCPSocketConfig](https://cloud.tencent.com/document/api/1552/80721#InferenceProbeTCPSocketConfig)

修改数据结构：

* [InferenceContainerConfig](https://cloud.tencent.com/document/api/1552/80721#InferenceContainerConfig)

	* 新增成员：HealthCheckConfig

* [InferenceContainerConfigForModify](https://cloud.tencent.com/document/api/1552/80721#InferenceContainerConfigForModify)

	* 新增成员：HealthCheckConfig

* [InferenceService](https://cloud.tencent.com/document/api/1552/80721#InferenceService)

	* 新增成员：AffinityConfig


### 第 176 次发布

发布时间：2026-11-27 02:39:37

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [HTTPUpstreamTimeoutParameters](https://cloud.tencent.com/document/api/1552/80721#HTTPUpstreamTimeoutParameters)

	* 新增成员：TCPConnectTimeout, KeepaliveTimeout


### 第 175 次发布

发布时间：2026-11-25 02:38:25

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ModifyOriginACL](https://cloud.tencent.com/document/api/1552/120405)

	* 新增入参：L7EnableMode, L4EnableMode


修改数据结构：

* [OriginACLInfo](https://cloud.tencent.com/document/api/1552/80721#OriginACLInfo)

	* 新增成员：L7EnableMode, L4EnableMode

* [WebSecurity](https://cloud.tencent.com/document/api/1552/80721#WebSecurity)

	* <font color="#dd0000">**修改成员**：</font>HostPolicy, Templates


### 第 174 次发布

发布时间：2026-11-24 03:50:22

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateCustomGroup](https://cloud.tencent.com/document/api/1552/141285)
* [DeleteCustomGroup](https://cloud.tencent.com/document/api/1552/141284)
* [DescribeCustomGroup](https://cloud.tencent.com/document/api/1552/141283)
* [DescribeCustomGroupReferences](https://cloud.tencent.com/document/api/1552/141282)
* [DescribeCustomGroups](https://cloud.tencent.com/document/api/1552/141281)
* [ModifyCustomGroup](https://cloud.tencent.com/document/api/1552/141280)

新增数据结构：

* [CustomGroup](https://cloud.tencent.com/document/api/1552/80721#CustomGroup)
* [CustomGroupItem](https://cloud.tencent.com/document/api/1552/80721#CustomGroupItem)
* [CustomGroupReference](https://cloud.tencent.com/document/api/1552/80721#CustomGroupReference)



## 边缘安全加速平台(teo) 版本：2022-01-06



## 高性能计算平台(thpc) 版本：2023-03-21

### 第 47 次发布

发布时间：2026-12-02 02:46:56

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [NodeOverview](https://cloud.tencent.com/document/api/1527/89579#NodeOverview)

	* 新增成员：PrivateIp, HealthStatus




## 高性能计算平台(thpc) 版本：2022-04-01



## 高性能计算平台(thpc) 版本：2021-11-09



## TI-ONE 训练平台(tione) 版本：2021-11-11

### 第 150 次发布

发布时间：2026-12-02 02:47:35

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [CosPathInfo](https://cloud.tencent.com/document/api/851/75051#CosPathInfo)

	* 新增成员：MountParams


### 第 149 次发布

发布时间：2026-11-25 02:41:23

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ModifyTrainingTaskSchedulingPolicy](https://cloud.tencent.com/document/api/851/141321)

新增数据结构：

* [SchedulePolicy](https://cloud.tencent.com/document/api/851/75051#SchedulePolicy)



## TI-ONE 训练平台(tione) 版本：2019-10-22



## 容器服务(tke) 版本：2022-05-01

### 第 34 次发布

发布时间：2026-11-23 02:49:21

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [RegistryConfig](https://cloud.tencent.com/document/api/457/103206#RegistryConfig)
* [RegistryMirror](https://cloud.tencent.com/document/api/457/103206#RegistryMirror)

修改数据结构：

* [CreateNativeNodePoolParam](https://cloud.tencent.com/document/api/457/103206#CreateNativeNodePoolParam)

	* 新增成员：Registry

* [UpdateNativeNodePoolParam](https://cloud.tencent.com/document/api/457/103206#UpdateNativeNodePoolParam)

	* 新增成员：Registry




## 容器服务(tke) 版本：2018-05-25

### 第 242 次发布

发布时间：2026-11-26 03:09:30

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ClusterExternalConfig](https://cloud.tencent.com/document/api/457/31866#ClusterExternalConfig)

	* 新增成员：ProxyCLBMode




## TokenHub(tokenhub) 版本：2026-03-22

### 第 30 次发布

发布时间：2026-12-01 03:06:00

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeModelCapabilityList](https://cloud.tencent.com/document/api/1823/141602)

修改接口：

* [CreateEndpoint](https://cloud.tencent.com/document/api/1823/134036)

	* 新增入参：ServiceType


新增数据结构：

* [ModelCapability](https://cloud.tencent.com/document/api/1823/132279#ModelCapability)

### 第 29 次发布

发布时间：2026-11-25 02:45:06

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateTokenPlanApiKeys](https://cloud.tencent.com/document/api/1823/132278)

	* 新增入参：IpWhitelist, OverageEnabled

* [ModifyTokenPlanApiKey](https://cloud.tencent.com/document/api/1823/132273)

	* 新增入参：IpWhitelist


修改数据结构：

* [EndpointDetail](https://cloud.tencent.com/document/api/1823/132279#EndpointDetail)

	* 新增成员：WorkspaceId, OriginEndpointId, NightDiscountEnabled

* [ModelEndpointView](https://cloud.tencent.com/document/api/1823/132279#ModelEndpointView)

	* 新增成员：ModelChargeUnit, ModelImage, OfflineAt, DiscontinuedAt, NightDiscountEnabled

* [TokenPlanApiKeyListItem](https://cloud.tencent.com/document/api/1823/132279#TokenPlanApiKeyListItem)

	* 新增成员：IpWhitelist, OverageEnabled




## 实时音视频(trtc) 版本：2019-07-22

### 第 163 次发布

发布时间：2026-11-30 05:06:52

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [VoiceDesign](https://cloud.tencent.com/document/api/647/141521)

新增数据结构：

* [PreviewVoiceItem](https://cloud.tencent.com/document/api/647/44055#PreviewVoiceItem)

### 第 162 次发布

发布时间：2026-11-27 02:48:10

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [TTSParam](https://cloud.tencent.com/document/api/647/44055#TTSParam)

	* 新增成员：ExtraParams


### 第 161 次发布

发布时间：2026-11-26 03:15:24

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [AsyncTextToSpeech](https://cloud.tencent.com/document/api/647/130582)

	* 新增入参：TextSegments

	* 新增出参：CurrentTaskCount, MaxTaskCount

* [DescribeAsyncTextToSpeech](https://cloud.tencent.com/document/api/647/130581)

	* 新增出参：SegmentResults


新增数据结构：

* [AsyncTTSSegmentResult](https://cloud.tencent.com/document/api/647/44055#AsyncTTSSegmentResult)
* [AsyncTTSTextSegment](https://cloud.tencent.com/document/api/647/44055#AsyncTTSTextSegment)

### 第 160 次发布

发布时间：2026-11-25 02:47:14

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeFinanceCloudRoomUsage](https://cloud.tencent.com/document/api/647/141145)

	* 新增出参：Data


### 第 159 次发布

发布时间：2026-11-23 02:51:38

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [VoiceClone](https://cloud.tencent.com/document/api/647/122473)

	* 新增入参：PreviewText

	* 新增出参：PreviewUrl




## TSF-Polaris&ZK&网关(tse) 版本：2020-12-07

### 第 120 次发布

发布时间：2026-11-26 03:16:36

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeCloudNativeAPIGateways](https://cloud.tencent.com/document/api/1364/96752)

	* 新增入参：EnableRegionFilter


### 第 119 次发布

发布时间：2026-11-25 02:48:10

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeCloudNativeAPIGatewayRoutes](https://cloud.tencent.com/document/api/1364/94842)

	* 新增入参：ServiceId


修改数据结构：

* [LimitRule](https://cloud.tencent.com/document/api/1364/54942#LimitRule)

	* 新增成员：Enabled




## 云点播(vod) 版本：2024-07-18



## 云点播(vod) 版本：2018-07-17

### 第 299 次发布

发布时间：2026-12-01 03:14:03

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [ImageMaskInfo](https://cloud.tencent.com/document/api/266/31773#ImageMaskInfo)

修改数据结构：

* [ProcessImageAsyncInputExtendedParameter](https://cloud.tencent.com/document/api/266/31773#ProcessImageAsyncInputExtendedParameter)

	* 新增成员：MaskInfo


### 第 298 次发布

发布时间：2026-11-23 02:56:24

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AigcVideoTaskOutput](https://cloud.tencent.com/document/api/266/31773#AigcVideoTaskOutput)

	* 新增成员：TotalInputVideoDuration




## 私有网络(vpc) 版本：2017-03-12

### 第 316 次发布

发布时间：2026-11-24 04:23:32

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [SecurityGroup](https://cloud.tencent.com/document/api/215/15824#SecurityGroup)

	* 新增成员：ServiceManaged




## Web 应用防火墙(waf) 版本：2018-01-25

### 第 174 次发布

发布时间：2026-12-02 03:04:08

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AfterPayInstanceInfo](https://cloud.tencent.com/document/api/627/53609#AfterPayInstanceInfo)

	* 新增成员：RCEExtendPkg




## 数据开发治理平台 WeData(wedata) 版本：2025-08-06

### 第 29 次发布

发布时间：2026-11-25 03:03:14

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateTriggerWorkflow](https://cloud.tencent.com/document/api/1267/127267)

	* 新增入参：WorkflowLabels

* [ListCodeFolderContents](https://cloud.tencent.com/document/api/1267/123602)

	* 新增入参：SubmitStatusFilter

* [UpdateTriggerWorkflow](https://cloud.tencent.com/document/api/1267/127241)

	* 新增入参：WorkflowLabels


新增数据结构：

* [TriggerTableUpdateRecord](https://cloud.tencent.com/document/api/1267/123643#TriggerTableUpdateRecord)
* [WorkflowLabel](https://cloud.tencent.com/document/api/1267/123643#WorkflowLabel)

修改数据结构：

* [TriggerTaskRunBrief](https://cloud.tencent.com/document/api/1267/123643#TriggerTaskRunBrief)

	* 新增成员：TriggerTableUpdateRecords

* [TriggerWorkflowDetail](https://cloud.tencent.com/document/api/1267/123643#TriggerWorkflowDetail)

	* 新增成员：WorkflowLabels

* [TriggerWorkflowRunBrief](https://cloud.tencent.com/document/api/1267/123643#TriggerWorkflowRunBrief)

	* 新增成员：TriggerTableUpdateRecords, WorkflowLabels

* [UpdateTriggerWorkflowPartially](https://cloud.tencent.com/document/api/1267/123643#UpdateTriggerWorkflowPartially)

	* 新增成员：WorkflowLabels

* [WorkflowTriggerConfig](https://cloud.tencent.com/document/api/1267/123643#WorkflowTriggerConfig)

	* 新增成员：TableQualifiers, TriggerPolicy




## 数据开发治理平台 WeData(wedata) 版本：2021-08-20

### 第 210 次发布

发布时间：2026-11-25 03:00:18

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [WorkflowLabel](https://cloud.tencent.com/document/api/1267/76336#WorkflowLabel)

修改数据结构：

* [WorkflowDsDTO](https://cloud.tencent.com/document/api/1267/76336#WorkflowDsDTO)

	* 新增成员：WorkflowLabels


### 第 209 次发布

发布时间：2026-11-23 03:04:33

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [LogDiagnosisRules](https://cloud.tencent.com/document/api/1267/76336#LogDiagnosisRules)

修改数据结构：

* [InstanceLogInfoOpsDto](https://cloud.tencent.com/document/api/1267/76336#InstanceLogInfoOpsDto)

	* 新增成员：LogDiagnosisRules




## WorkBuddy Enterprise(workbuddyenterprise) 版本：2026-07-09

### 第 12 次发布

发布时间：2026-12-01 03:29:01

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeAgent](https://cloud.tencent.com/document/api/1831/138577)

	* 新增出参：CreatorUin, MemoryEnabled, MemoryEvolutionEnabled

* [ModifyAgent](https://cloud.tencent.com/document/api/1831/138575)

	* 新增入参：MemoryEnabled, MemoryEvolutionEnabled


### 第 11 次发布

发布时间：2026-11-30 05:48:43

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAgent](https://cloud.tencent.com/document/api/1831/138579)

	* 新增入参：MemoryEnabled


修改数据结构：

* [AgentItem](https://cloud.tencent.com/document/api/1831/138580#AgentItem)

	* 新增成员：MemoryEnabled


### 第 10 次发布

发布时间：2026-11-24 04:45:22

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAgentSession](https://cloud.tencent.com/document/api/1831/138630)

	* 新增入参：MetricEntry

* [DeleteSessionArtifactList](https://cloud.tencent.com/document/api/1831/140523)

	* 新增入参：SessionId, ArtifactIds

	* 新增出参：DeletedCount

* [DescribeSessionArtifactDownloadUrl](https://cloud.tencent.com/document/api/1831/140522)

	* 新增入参：ArtifactId, ExpiredSeconds

	* 新增出参：DownloadUrl, ExpiredTime, FileName, FileSizeBytes, FileSha256

* [DescribeSessionArtifactList](https://cloud.tencent.com/document/api/1831/140521)

	* 新增入参：SessionId, Offset, Limit, Filters

	* 新增出参：TotalCount, ArtifactSet


新增数据结构：

* [SessionArtifactDetail](https://cloud.tencent.com/document/api/1831/138580#SessionArtifactDetail)



## 元宝搜索(wsa) 版本：2025-05-08

### 第 7 次发布

发布时间：2026-11-23 03:09:52

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [SearchPro](https://cloud.tencent.com/document/api/1806/121811)

	* 新增入参：Switch




