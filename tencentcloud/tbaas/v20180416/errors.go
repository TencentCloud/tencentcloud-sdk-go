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

package v20180416

const (
	// 此产品的特有错误码

	// CAM签名/鉴权错误。
	AUTHFAILURE = "AuthFailure"

	// 用户无权限访问。
	AUTHFAILURE_UNAUTHORIZEDOPERATION = "AuthFailure.UnauthorizedOperation"

	// 用户Appid与Uin不匹配。
	FAILEDOPERATION_APPIDNOMATCHUIN = "FailedOperation.AppidNoMatchUin"

	// 为带来更好的服务与体验，长安链体验网络维护升级中，请稍后再试。
	FAILEDOPERATION_BAASSTOPSERVING = "FailedOperation.BaaSStopServing"

	// Bcos网络异常。
	FAILEDOPERATION_BCOSSERVICE = "FailedOperation.BcosService"

	// 检查CSR文件非法。
	FAILEDOPERATION_CACHECKCSR = "FailedOperation.CaCheckCsr"

	// 数据库操作错误。
	FAILEDOPERATION_CADBOPTION = "FailedOperation.CaDbOption"

	// 证书已经存在。
	FAILEDOPERATION_CAEXSIT = "FailedOperation.CaExsit"

	// 产生密钥对失败。
	FAILEDOPERATION_CAGENKEY = "FailedOperation.CaGenkey"

	// 初始化CA失败。
	FAILEDOPERATION_CAINIT = "FailedOperation.CaInit"

	// 输入参数非法。
	FAILEDOPERATION_CAINPUTPARAM = "FailedOperation.CaInputParam"

	// 证书不存在。
	FAILEDOPERATION_CANOEXIST = "FailedOperation.CaNoExist"

	// 注销证书失败。
	FAILEDOPERATION_CAREVOKE = "FailedOperation.CaRevoke"

	// 根证书不存在。
	FAILEDOPERATION_CAROOTNONEXIST = "FailedOperation.CaRootNonExist"

	// CA内部错误。
	FAILEDOPERATION_CASERVICE = "FailedOperation.CaService"

	// 签发证书失败。
	FAILEDOPERATION_CASIGNCERT = "FailedOperation.CaSignCert"

	// CFCA云API申请证书失败。
	FAILEDOPERATION_CAYUNAPIAPPLYCERT = "FailedOperation.CaYunApiApplyCert"

	// CFCA云API错误。
	FAILEDOPERATION_CAYUNAPICOMMON = "FailedOperation.CaYunApiCommon"

	// 合约在该通道已经初始化。
	FAILEDOPERATION_CHAINCODECHANNELEXIST = "FailedOperation.ChainCodeChannelExist"

	// 合约已存在。
	FAILEDOPERATION_CHAINCODEEXIST = "FailedOperation.ChainCodeExist"

	// 合约文件名称已被占用。
	FAILEDOPERATION_CHAINCODEFILEEXIST = "FailedOperation.ChainCodeFileExist"

	// 组织已经加入了智能合约。
	FAILEDOPERATION_CHAINCODEGROUPEXIST = "FailedOperation.ChainCodeGroupExist"

	// 合约在该节点已经安装。
	FAILEDOPERATION_CHAINCODEPEEREXIST = "FailedOperation.ChainCodePeerExist"

	// 合约调用失败
	FAILEDOPERATION_CHAINMAKERCHAINCODEINVOKEFAILED = "FailedOperation.ChainMakerChaincodeInvokeFailed"

	// 合约查询失败
	FAILEDOPERATION_CHAINMAKERCHAINCODEQUERYFAILED = "FailedOperation.ChainMakerChaincodeQueryFailed"

	// []chaincode运行action非法["instantiate", "invoke", "query"]。
	FAILEDOPERATION_CHAINCODEDEVACTION = "FailedOperation.ChaincodeDevAction"

	// []已经存在。
	FAILEDOPERATION_CHAINCODEDEVALREADYEXIST = "FailedOperation.ChaincodeDevAlreadyExist"

	// chaincode调用参数为空。
	FAILEDOPERATION_CHAINCODEDEVCALLNULLPARAM = "FailedOperation.ChaincodeDevCallNullParam"

	// chaincode编译错误。
	FAILEDOPERATION_CHAINCODEDEVCOMPILE = "FailedOperation.ChaincodeDevCompile"

	// 数据库操作错误。
	FAILEDOPERATION_CHAINCODEDEVDBOPTION = "FailedOperation.ChaincodeDevDbOption"

	// chaincode安装失败。
	FAILEDOPERATION_CHAINCODEDEVINSTALL = "FailedOperation.ChaincodeDevInstall"

	// chaincode实例化失败。
	FAILEDOPERATION_CHAINCODEDEVINSTANTIATE = "FailedOperation.ChaincodeDevInstantiate"

	// 智能合约不存在。
	FAILEDOPERATION_CHAINCODEDEVNOEXIST = "FailedOperation.ChaincodeDevNoExist"

	// 智能合约IDE访问限制。
	FAILEDOPERATION_CHAINCODEDEVPERMISSIONDENIED = "FailedOperation.ChaincodeDevPermissionDenied"

	// [] chaincode运行失败。
	FAILEDOPERATION_CHAINCODEDEVRUN = "FailedOperation.ChaincodeDevRun"

	// []保存chaincode失败。
	FAILEDOPERATION_CHAINCODEDEVSAVE = "FailedOperation.ChaincodeDevSave"

	// chaincode实例启动失败。
	FAILEDOPERATION_CHAINCODEDEVSTARTUP = "FailedOperation.ChaincodeDevStartup"

	// []chaincode状态异常。
	FAILEDOPERATION_CHAINCODEDEVSTATUS = "FailedOperation.ChaincodeDevStatus"

	// 保存chaincode到cos失败。
	FAILEDOPERATION_CHAINCODEDEVTOCOS = "FailedOperation.ChaincodeDevToCos"

	// 智能合约未编译。
	FAILEDOPERATION_CHAINCODENOCOMPILE = "FailedOperation.ChaincodeNoCompile"

	// 该版本智能合约已存在。
	FAILEDOPERATION_CHAINCODEVERSIONEXIST = "FailedOperation.ChaincodeVersionExist"

	// 通道变更中，暂时无法进行其他变更操作。
	FAILEDOPERATION_CHANNELCONFIGCHANGING = "FailedOperation.ChannelConfigChanging"

	// 通道已存在。
	FAILEDOPERATION_CHANNELEXIST = "FailedOperation.ChannelExist"

	// 组织已经加入了通道。
	FAILEDOPERATION_CHANNELGROUPEXIST = "FailedOperation.ChannelGroupExist"

	// [[]]未加入通道，没有邀请权限。
	FAILEDOPERATION_CHANNELINVITEAUTH = "FailedOperation.ChannelInviteAuth"

	// 节点已经加入了通道。
	FAILEDOPERATION_CHANNELPEEREXIT = "FailedOperation.ChannelPeerExit"

	// [[]]未加入网络，没有邀请权限。
	FAILEDOPERATION_CLUSTERINVITEAUTH = "FailedOperation.ClusterInviteAuth"

	// Bcos不能编译已经部署的合约。
	FAILEDOPERATION_COMPILEDEPLOYEDCONTRACT = "FailedOperation.CompileDeployedContract"

	// Bcos不能编译正在部署的合约。
	FAILEDOPERATION_COMPILEDEPLOYINGCONTRACT = "FailedOperation.CompileDeployingContract"

	// 联盟认证类型出错，创建者需实名认证。
	FAILEDOPERATION_CONSORTIUMAUTHTYPE = "FailedOperation.ConsortiumAuthType"

	// [[]]未加入联盟，没有邀请权限。
	FAILEDOPERATION_CONSORTIUMINVITEAUTH = "FailedOperation.ConsortiumInviteAuth"

	// 该联盟成员已加入，请勿重复邀请。
	FAILEDOPERATION_CONSORTIUMMEMBEREXIST = "FailedOperation.ConsortiumMemberExist"

	// 联盟ID出错。
	FAILEDOPERATION_CONSORTIUMMEMBERID = "FailedOperation.ConsortiumMemberId"

	// 联盟[[]]已存在。
	FAILEDOPERATION_CONSORTIUMNAMEEXIST = "FailedOperation.ConsortiumNameExist"

	// Bcos只能由该合约所属机构执行操作。
	FAILEDOPERATION_CONTRACTEDITEDBYOTHERAGENCY = "FailedOperation.ContractEditedByOtherAgency"

	// 获取文件失败。
	FAILEDOPERATION_COSFILEERR = "FailedOperation.CosFileErr"

	// 联盟创建失败。
	FAILEDOPERATION_CREATECONSORTIUM = "FailedOperation.CreateConsortium"

	// 数据库操作异常。
	FAILEDOPERATION_DATABASEEXCEPTION = "FailedOperation.DatabaseException"

	// Bcos合约已部署，无法删除。
	FAILEDOPERATION_DELETEDEPLOYEDCONTRACT = "FailedOperation.DeleteDeployedContract"

	// Bcos合约正在部署，无法删除。
	FAILEDOPERATION_DELETEDEPLOYINGCONTRACT = "FailedOperation.DeleteDeployingContract"

	// Bcos不能部署未编译的合约。
	FAILEDOPERATION_DEPLOYCONTRACTNOTCOMPILE = "FailedOperation.DeployContractNotCompile"

	// 背书策略名称已被占用。
	FAILEDOPERATION_ENDORSEMENTEXIST = "FailedOperation.EndorsementExist"

	// 事件内容错误：通道ID为空。
	FAILEDOPERATION_EVENTCONTENTCHANNEL = "FailedOperation.EventContentChannel"

	// Task已处理，请勿重复操作。
	FAILEDOPERATION_EVENTTASKDEAL = "FailedOperation.EventTaskDeal"

	// 代办任务ID错误。
	FAILEDOPERATION_EVENTTASKID = "FailedOperation.EventTaskId"

	// 添加组织失败。
	FAILEDOPERATION_FABRICADDORG = "FailedOperation.FabricAddOrg"

	// 区块详情查询失败。
	FAILEDOPERATION_FABRICBLOCKDETAIL = "FailedOperation.FabricBlockDetail"

	// 区块不存在。
	FAILEDOPERATION_FABRICBLOCKNOEXIST = "FailedOperation.FabricBlockNoExist"

	// 区块列表查询失败。
	FAILEDOPERATION_FABRICBLOCKQUERY = "FailedOperation.FabricBlockQuery"

	// 合约已存在。
	FAILEDOPERATION_FABRICCHAINCODEEXIST = "FailedOperation.FabricChaincodeExist"

	// 合约调用失败。
	FAILEDOPERATION_FABRICCHAINCODEINVOKEFAILED = "FailedOperation.FabricChaincodeInvokeFailed"

	// 合约不存在。
	FAILEDOPERATION_FABRICCHAINCODENOEXIST = "FailedOperation.FabricChaincodeNoExist"

	// 合约查询失败。
	FAILEDOPERATION_FABRICCHAINCODEQUERYFAILED = "FailedOperation.FabricChaincodeQueryFailed"

	// 更改通道配置失败。
	FAILEDOPERATION_FABRICCHANNELCONFIG = "FailedOperation.FabricChannelConfig"

	// 集群添加组织失败。
	FAILEDOPERATION_FABRICCLUSTERADDORG = "FailedOperation.FabricClusterAddOrg"

	// 提交失败。
	FAILEDOPERATION_FABRICCOMMIT = "FailedOperation.FabricCommit"

	// 计算更新文件失败。
	FAILEDOPERATION_FABRICCOMPUTEUPDATECONFIG = "FailedOperation.FabricComputeUpdateConfig"

	// 创建channel失败。
	FAILEDOPERATION_FABRICCREATECHANNEL = "FailedOperation.FabricCreateChannel"

	// enroll 用户失败。
	FAILEDOPERATION_FABRICENROLLUSER = "FailedOperation.FabricEnrollUser"

	// event hub失败。
	FAILEDOPERATION_FABRICEVENTHUB = "FailedOperation.FabricEventHub"

	// 获取配置失败。
	FAILEDOPERATION_FABRICFETCHCONFIG = "FailedOperation.FabricFetchConfig"

	// 查询block失败。
	FAILEDOPERATION_FABRICGETBLOCK = "FailedOperation.FabricGetBlock"

	// 获取channel失败。
	FAILEDOPERATION_FABRICGETCHANNEL = "FailedOperation.FabricGetChannel"

	// 获取client失败。
	FAILEDOPERATION_FABRICGETCLIENT = "FailedOperation.FabricGetClient"

	// 获取target peer失败。
	FAILEDOPERATION_FABRICGETTARGET = "FailedOperation.FabricGetTarget"

	// 初始化chaincode失败。
	FAILEDOPERATION_FABRICINITCHAINCODE = "FailedOperation.FabricInitChaincode"

	// 插入db失败。
	FAILEDOPERATION_FABRICINSERTDB = "FailedOperation.FabricInsertDb"

	// 加入channel失败。
	FAILEDOPERATION_FABRICJOINCHANNEL = "FailedOperation.FabricJoinChannel"

	// 背书失败。
	FAILEDOPERATION_FABRICPROPOSAL = "FailedOperation.FabricProposal"

	// 注册用户失败。
	FAILEDOPERATION_FABRICREGISTERUSER = "FailedOperation.FabricRegisterUser"

	// fabric请求参数错误。
	FAILEDOPERATION_FABRICREQUESTPARAMS = "FailedOperation.FabricRequestParams"

	// 参数验证失败。
	FAILEDOPERATION_FABRICREQUSTPARAMS = "FailedOperation.FabricRequstParams"

	// 交易详情查询失败。
	FAILEDOPERATION_FABRICTRANSACTIONDETAIL = "FailedOperation.FabricTransactionDetail"

	// 交易不存在。
	FAILEDOPERATION_FABRICTRANSACTIONNOEXIST = "FailedOperation.FabricTransactionNoExist"

	// 交易列表查询失败。
	FAILEDOPERATION_FABRICTRANSACTIONQUERY = "FailedOperation.FabricTransactionQuery"

	// fabric交易错误。
	FAILEDOPERATION_FABRICTX = "FailedOperation.FabricTx"

	// Txid 查询失败。
	FAILEDOPERATION_FABRICTXIDQUERY = "FailedOperation.FabricTxIdQuery"

	// fabric invoke交易错误。
	FAILEDOPERATION_FABRICTXINVOKE = "FailedOperation.FabricTxInvoke"

	// fabric query交易错误。
	FAILEDOPERATION_FABRICTXQUERY = "FailedOperation.FabricTxQuery"

	// fabric query交易错误, 无正确。
	FAILEDOPERATION_FABRICTXQUERYNONE = "FailedOperation.FabricTxQueryNone"

	// 更新channel失败。
	FAILEDOPERATION_FABRICUPDATECHANNEL = "FailedOperation.FabricUpdateChannel"

	// 用户enroll失败。
	FAILEDOPERATION_FABRICUSERENROLL = "FailedOperation.FabricUserEnroll"

	// 写chaincode文件失败。
	FAILEDOPERATION_FABRICWRITECHAINCODEFILE = "FailedOperation.FabricWriteChaincodeFile"

	// 通道配置信息生成失败。
	FAILEDOPERATION_FAILCHANNELCONF = "FailedOperation.FailChannelConf"

	// 计费服务数据库错误。
	FAILEDOPERATION_FEEDBINVALID = "FailedOperation.FeeDbInvalid"

	// 计费服务参数错误。
	FAILEDOPERATION_FEEPARAMINVALID = "FailedOperation.FeeParamInvalid"

	// 计费服务后台错误。
	FAILEDOPERATION_FEESERVERERROR = "FailedOperation.FeeServerError"

	// Bcos前置服务调用失败。
	FAILEDOPERATION_FRONTREQUESTFAIL = "FailedOperation.FrontRequestFail"

	// 获取容器云集群token失败。
	FAILEDOPERATION_GETCONTAINERTOKEN = "FailedOperation.GetContainerToken"

	// 获取用户信息失败。
	FAILEDOPERATION_GETUSERINFO = "FailedOperation.GetUserInfo"

	// 该组织已经在网络邀请列表中，请勿重复邀请。
	FAILEDOPERATION_GROUPALREADYINVITED = "FailedOperation.GroupAlreadyInvited"

	// [[]]已加入通道，请勿重复邀请。
	FAILEDOPERATION_GROUPEXISTINCHANNEL = "FailedOperation.GroupExistInChannel"

	// 用户非法操作。
	FAILEDOPERATION_GROUPILLEGAL = "FailedOperation.GroupIllegal"

	// 异步任务插入出错。
	FAILEDOPERATION_INSERTASYNTASK = "FailedOperation.InsertAsynTask"

	// 接口限定地域与指定地域不匹配。
	FAILEDOPERATION_INTERFACEREGIONERROR = "FailedOperation.InterfaceRegionError"

	// 用户无权限访问。
	FAILEDOPERATION_INVALIDAUTH = "FailedOperation.InvalidAuth"

	// 网络资源失效。
	FAILEDOPERATION_INVALIDCLUSTERRESOURCE = "FailedOperation.InvalidClusterResource"

	// Bcos无效的群组编号。
	FAILEDOPERATION_INVALIDGROUPPK = "FailedOperation.InvalidGroupPk"

	// Bcos无效的私钥用户信息。
	FAILEDOPERATION_INVALIDKEYUSER = "FailedOperation.InvalidKeyUser"

	// 用户非法操作。
	FAILEDOPERATION_INVALIDOPERATION = "FailedOperation.InvalidOperation"

	// 交易请求异常。
	FAILEDOPERATION_MANAGESERVICE = "FailedOperation.ManageService"

	// 该用户已经在联盟邀请列表中，请勿重复邀请。
	FAILEDOPERATION_MEMBERALREADYINVITED = "FailedOperation.MemberAlreadyInvited"

	// Bcos新建合约失败。
	FAILEDOPERATION_NEWCONTRACT = "FailedOperation.NewContract"

	// 合约没有在通道初始化。
	FAILEDOPERATION_NOCHAINCODECHANNEL = "FailedOperation.NoChainCodeChannel"

	// 组织没有加入合约。
	FAILEDOPERATION_NOCHAINCODEGROUP = "FailedOperation.NoChainCodeGroup"

	// 合约没有在节点安装。
	FAILEDOPERATION_NOCHAINCODEPEER = "FailedOperation.NoChainCodePeer"

	// 智能合约不存在。
	FAILEDOPERATION_NOCHAINCODE = "FailedOperation.NoChaincode"

	// 组织没有加入通道。
	FAILEDOPERATION_NOCHANNELGROUP = "FailedOperation.NoChannelGroup"

	// 节点没有加入通道。
	FAILEDOPERATION_NOCHANNELPEER = "FailedOperation.NoChannelPeer"

	// 对象不存在。
	FAILEDOPERATION_NOOBJECT = "FailedOperation.NoObject"

	// 没有可用节点。
	FAILEDOPERATION_NOPEER = "FailedOperation.NoPeer"

	// 非用户申请证书，无法吊销。
	FAILEDOPERATION_NONUSERCERT = "FailedOperation.NonUserCert"

	// Bcos合约未部署。
	FAILEDOPERATION_NOTDEPLOYEDCONTRACT = "FailedOperation.NotDeployedContract"

	// 只有所有者可以操作。
	FAILEDOPERATION_NOTOWNGROUP = "FailedOperation.NotOwnGroup"

	// 私有连接数量达到上限。
	FAILEDOPERATION_PRIVATELINKLIMIT = "FailedOperation.PrivateLinkLimit"

	// 消息推送失败。
	FAILEDOPERATION_SENDMESSAGE = "FailedOperation.SendMessage"

	// 服务调用失败，请检查参数。
	FAILEDOPERATION_SERVICEFAILED = "FailedOperation.ServiceFailed"

	// 操作状态不匹配。
	FAILEDOPERATION_STATUSNOMATCH = "FailedOperation.StatusNoMatch"

	// 后台服务请求超时。
	FAILEDOPERATION_TIMEOUTURL = "FailedOperation.TimeOutUrl"

	// 交易执行超时，请稍后再试。
	FAILEDOPERATION_TRANSACTIONTIMEOUT = "FailedOperation.TransactionTimeout"

	// 获取用户认证类型出错。
	FAILEDOPERATION_USERAUTHTYPE = "FailedOperation.UserAuthType"

	// 您因违反用户协议，目前无法使用长安链体验网络。
	FAILEDOPERATION_USERINBLACKLIST = "FailedOperation.UserInBlackList"

	// 用户未加入体验网络。
	FAILEDOPERATION_USERNOJOINDEMOCLUSTER = "FailedOperation.UserNoJoinDemoCluster"

	// 合约文件名称已被占用。
	INTERNALERROR_CHAINCODENAME = "InternalError.ChaincodeName"

	// Bcos数据库操作异常，请重试。
	INTERNALERROR_DBERROR = "InternalError.DBError"

	// 服务器异常，请重试。
	INTERNALERROR_FAILURL = "InternalError.FailUrl"

	// Flask内部错误。
	INTERNALERROR_FLASKEXCEPTION = "InternalError.FlaskException"

	// Bcos无效的合约参数。
	INTERNALERROR_INVALIDCONTRACTPARAM = "InternalError.InvalidContractParam"

	// Bcos不支持的请求类型。
	INTERNALERROR_METHODTYPENOTSUPPORT = "InternalError.MethodTypeNotSupport"

	// 错误码未定义。
	INTERNALERROR_NODEFINEERROR = "InternalError.NoDefineError"

	// 内部错误，请稍后重试或者联系技术人员
	INTERNALERROR_SERVERERROR = "InternalError.ServerError"

	// 服务器异常。
	INTERNALERROR_SERVEREXCEPTION = "InternalError.ServerException"

	// 服务异常，请重试。
	INTERNALERROR_SERVICEERROR = "InternalError.ServiceError"

	// 交易服务异常，请重试。
	INTERNALERROR_SERVICEPANIC = "InternalError.ServicePanic"

	// 交易服务内部错误。
	INTERNALERROR_TRANSACTIONSERVICE = "InternalError.TransactionService"

	// 交易服务未知错误，请重试。
	INTERNALERROR_UNKNOWNERROR = "InternalError.UnknownError"

	// Bcos账号参数错误。
	INVALIDPARAMETER_ACCOUNTPARAMERROR = "InvalidParameter.AccountParamError"

	// Bcos无效的机构信息。
	INVALIDPARAMETER_AGENCYINVALID = "InvalidParameter.AgencyInvalid"

	// Bcos新增机构网络关联信息入参错误。
	INVALIDPARAMETER_AGENCYNETPARAMINVALID = "InvalidParameter.AgencyNetParamInvalid"

	// Bcos所属联盟编号不能为空。
	INVALIDPARAMETER_ALLIANCEIDOFNETEMPTY = "InvalidParameter.AllianceIdOfNetEmpty"

	// Bcos无效的合约编号。
	INVALIDPARAMETER_CONTRACTIDINVALID = "InvalidParameter.ContractIdInvalid"

	// Bcos数据已存在，请勿重复添加。
	INVALIDPARAMETER_DATAHADEXIST = "InvalidParameter.DataHadExist"

	// Bcos无效参数。
	INVALIDPARAMETER_EMPTYPARAM = "InvalidParameter.EmptyParam"

	// Bcos无效的失效时间。
	INVALIDPARAMETER_EXPIRETIMEINVALID = "InvalidParameter.ExpireTimeInvalid"

	// Bcos前置的IP或端口无效。
	INVALIDPARAMETER_FRONTCONNFAIL = "InvalidParameter.FrontConnFail"

	// Bcos IP格式错误。
	INVALIDPARAMETER_FRONTIPINVALID = "InvalidParameter.FrontIpInvalid"

	// Bcos新增前置服务参数错误。
	INVALIDPARAMETER_FRONTPARAMERROR = "InvalidParameter.FrontParamError"

	// Bcos前置服务调用失败。
	INVALIDPARAMETER_FRONTREQUESTFAIL = "InvalidParameter.FrontRequestFail"

	// 输入参数存在违规内容。
	INVALIDPARAMETER_INPUTDATAVIOLATION = "InvalidParameter.InputDataViolation"

	// Bcos无效的合约参数。
	INVALIDPARAMETER_INVALIDCONTRACTARG = "InvalidParameter.InvalidContractArg"

	// Bcos无效的网络编号。
	INVALIDPARAMETER_NETIDINVALID = "InvalidParameter.NetIdInvalid"

	// Bcos网络参数错误。
	INVALIDPARAMETER_NETPARAMERROR = "InvalidParameter.NetParamError"

	// Bcos新增私钥用户参数错误。
	INVALIDPARAMETER_NEWKEYUSERPARAMERROR = "InvalidParameter.NewKeyUserParamError"

	// Bcos无可删信息,请确认后重试。
	INVALIDPARAMETER_NOINFOTODELETE = "InvalidParameter.NoInfoToDelete"

	// Bcos没有有效的前置服务信息。
	INVALIDPARAMETER_NOTFOUNDVALIDFRONT = "InvalidParameter.NotFoundValidFront"

	// Bcos不能重复部署合约。
	INVALIDPARAMETER_REDEPLOYEDCONTRACT = "InvalidParameter.ReDeployedContract"

	// Bcos合约正在部署中，请勿重复操作。
	INVALIDPARAMETER_REDEPLOYINGCONTRACT = "InvalidParameter.ReDeployingContract"

	// Bcos无效的角色。
	INVALIDPARAMETER_ROLEINVALID = "InvalidParameter.RoleInvalid"

	// 参数取值错误。
	INVALIDPARAMETERVALUE = "InvalidParameterValue"

	// 证书DN不存在。
	INVALIDPARAMETERVALUE_CERTDN = "InvalidParameterValue.CertDn"

	// 合约文件名称已被占用。
	INVALIDPARAMETERVALUE_CHAINCODENAME = "InvalidParameterValue.ChaincodeName"

	// 参数格式不正确。
	INVALIDPARAMETERVALUE_ILLEGALFORMAT = "InvalidParameterValue.IllegalFormat"

	// 请求参数错误。
	INVALIDPARAMETERVALUE_ILLEGALVALUE = "InvalidParameterValue.IllegalValue"

	// 参数值为空。
	INVALIDPARAMETERVALUE_PARAMETEREMPTY = "InvalidParameterValue.ParameterEmpty"

	// 缺少参数错误。
	MISSINGPARAMETER = "MissingParameter"

	// Bcos缺少参数。
	MISSINGPARAMETER_EMPTYPARAM = "MissingParameter.EmptyParam"

	// 只有所有者可以操作。
	OPERATIONDENIED_NOTOWNER = "OperationDenied.NotOwner"

	// Bcos查询不到数据。
	RESOURCENOTFOUND_EMPTYDATA = "ResourceNotFound.EmptyData"
)
