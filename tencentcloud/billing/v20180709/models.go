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

package v20180709

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type ActionSummaryOverviewItem struct {
	// 交易类型编码
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 交易类型：如包年包月新购、包年包月续费、按量计费扣费等类型
	ActionTypeName *string `json:"ActionTypeName,omitnil,omitempty" name:"ActionTypeName"`

	// 费用所占百分比，两位小数
	RealTotalCostRatio *string `json:"RealTotalCostRatio,omitnil,omitempty" name:"RealTotalCostRatio"`

	// <p>优惠后总价，单位：元</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// <p>现金账户支出：通过现金账户支付的金额，单位：元</p>
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// <p>赠送账户支出：使用赠送金支付的金额，单位：元</p>
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// <p>优惠券支出：使用各类优惠券（如代金券、现金券等）支付的金额，单位：元</p>
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// <p>分成金账户支出：通过分成金账户支付的金额，单位：元</p>
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// 账单月份，格式2019-08
	BillMonth *string `json:"BillMonth,omitnil,omitempty" name:"BillMonth"`

	// 原价，单位为元。TotalCost字段自账单3.0（即2021-05）之后开始生效，账单3.0之前返回"-"。合同价的情况下，TotalCost字段与官网价格存在差异，也返回“-”。
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`
}

type AdjustInfoDetail struct {
	// 支付者UIN：支付者的账号 ID，账号 ID 是用户在腾讯云的唯一账号标识
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// 账单月份，格式：yyyy-MM
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// 调整类型
	// 调账：manualAdjustment
	// 补结算：supplementarySettlement
	// 重结算：reSettlement
	AdjustType *string `json:"AdjustType,omitnil,omitempty" name:"AdjustType"`

	// 调整单号
	AdjustNum *string `json:"AdjustNum,omitnil,omitempty" name:"AdjustNum"`

	// 异常调整完成时间，格式：yyyy-MM-dd HH:mm:ss
	AdjustCompletionTime *string `json:"AdjustCompletionTime,omitnil,omitempty" name:"AdjustCompletionTime"`

	// <p>调整金额</p><p>单位：元</p>
	AdjustAmount *float64 `json:"AdjustAmount,omitnil,omitempty" name:"AdjustAmount"`
}

type AllocationAverageData struct {
	// 起始月份
	BeginMonth *string `json:"BeginMonth,omitnil,omitempty" name:"BeginMonth"`

	// 结束月份
	EndMonth *string `json:"EndMonth,omitnil,omitempty" name:"EndMonth"`

	// <p>优惠后总价，单位为元</p><p>合计费用(折后总额)平均值</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`
}

type AllocationBillTrendDetail struct {
	// 账单月份
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// 账单月份展示名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>优惠后总价，单位为元</p><p>合计费用(折后总额)：分账单元总费用，归集费用(折后总额) + 分摊费用(折后总额)</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`
}

type AllocationDetail struct {
	// <p>分账单元唯一标识</p>
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// <p>分账单元名称</p>
	TreeNodeUniqKeyName *string `json:"TreeNodeUniqKeyName,omitnil,omitempty" name:"TreeNodeUniqKeyName"`

	// <p>日期：结算日期</p>
	BillDate *string `json:"BillDate,omitnil,omitempty" name:"BillDate"`

	// <p>支付者 UIN：支付者的账号 ID，账号 ID 是用户在腾讯云的唯一账号标识</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// <p>使用者 UIN：实际使用资源的账号 ID</p>
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// <p>操作者 UIN：操作者账号 ID（预付费资源下单或后付费操作开通资源账号的ID或者角色 ID）</p>
	OperateUin *string `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// <p>产品编码</p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>产品名称：用户所采购的各类云产品</p>
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// <p>计费模式编码</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>计费模式：资源的计费模式，区分为包年包月和按量计费</p>
	PayModeName *string `json:"PayModeName,omitnil,omitempty" name:"PayModeName"`

	// <p>项目ID</p>
	ProjectId *uint64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>项目名称：资源归属的项目，用户在控制台给资源自主分配项目，未分配则是默认项目</p>
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// <p>地域ID</p>
	RegionId *uint64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>地域名称：资源所属地域</p>
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// <p>可用区ID</p>
	ZoneId *uint64 `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// <p>可用区：资源所属可用区</p>
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// <p>资源ID：不同产品因资源形态不同，资源内容不完全相同，如云服务器 CVM 为对应的实例 ID； 若该产品被分拆，则展示产品分拆后的分拆项 ID，如 COS 桶 ID，CDN 域名</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>实例名称：用户在控制台为资源设置的名称，如未设置默认为空；若该产品被分拆，则展示分拆产品分拆后的分拆项资源别名</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>实例类型编码</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>实例类型：购买的产品服务对应的实例类型，包括资源包、RI、SP、竞价实例。常规实例默认展示“-”</p>
	InstanceTypeName *string `json:"InstanceTypeName,omitnil,omitempty" name:"InstanceTypeName"`

	// <p>分拆项 ID：涉及分拆产品的分拆后的分拆项 ID，如 COS 桶 ID，CDN 域名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: SplitItemId is deprecated.
	SplitItemId *string `json:"SplitItemId,omitnil,omitempty" name:"SplitItemId"`

	// <p>分拆项名称：涉及分拆产品的分拆后的分拆项</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: SplitItemName is deprecated.
	SplitItemName *string `json:"SplitItemName,omitnil,omitempty" name:"SplitItemName"`

	// <p>子产品编码</p>
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// <p>子产品名称：用户采购的具体产品细分类型</p>
	ProductCodeName *string `json:"ProductCodeName,omitnil,omitempty" name:"ProductCodeName"`

	// <p>交易类型编码</p>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>交易类型：明细交易类型</p>
	ActionTypeName *string `json:"ActionTypeName,omitnil,omitempty" name:"ActionTypeName"`

	// <p>订单 ID：包年包月计费模式下订购的订单号</p>
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// <p>交易 ID：结算扣费单号</p>
	BillId *string `json:"BillId,omitnil,omitempty" name:"BillId"`

	// <p>扣费时间：结算扣费时间</p>
	PayTime *string `json:"PayTime,omitnil,omitempty" name:"PayTime"`

	// <p>开始使用时间：产品服务开始使用时间</p>
	FeeBeginTime *string `json:"FeeBeginTime,omitnil,omitempty" name:"FeeBeginTime"`

	// <p>结束使用时间：产品服务结束使用时间</p>
	FeeEndTime *string `json:"FeeEndTime,omitnil,omitempty" name:"FeeEndTime"`

	// <p>组件类型编码</p>
	ComponentCode *string `json:"ComponentCode,omitnil,omitempty" name:"ComponentCode"`

	// <p>组件类型：用户购买的产品或服务对应的组件大类</p>
	ComponentCodeName *string `json:"ComponentCodeName,omitnil,omitempty" name:"ComponentCodeName"`

	// <p>组件刊例价：组件的官网原始单价（如客户享受一口价/合同价则默认不展示）</p>
	SinglePrice *string `json:"SinglePrice,omitnil,omitempty" name:"SinglePrice"`

	// <p>组件单价：组件的折后单价，组件单价 = 刊例价 * 折扣</p>
	ContractPrice *string `json:"ContractPrice,omitnil,omitempty" name:"ContractPrice"`

	// <p>组件价格单位：组件价格的单位，单位构成：元/用量单位/时长单位</p>
	SinglePriceUnit *string `json:"SinglePriceUnit,omitnil,omitempty" name:"SinglePriceUnit"`

	// <p>组件用量：该组件实际结算用量，组件用量=组件原始用量-抵扣用量（含资源包）</p>
	UsedAmount *string `json:"UsedAmount,omitnil,omitempty" name:"UsedAmount"`

	// <p>组件用量单位：组件用量对应的单位</p>
	UsedAmountUnit *string `json:"UsedAmountUnit,omitnil,omitempty" name:"UsedAmountUnit"`

	// <p>使用时长：资源使用的时长，组件用量=组件原始使用时长-抵扣时长（含资源包）</p>
	TimeSpan *string `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// <p>时长单位：资源使用时长的单位</p>
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// <p>备注属性（实例配置）：其他备注信息，如预留实例的预留实例类型和交易类型、CCN 产品的两端地域信息</p>
	ReserveDetail *string `json:"ReserveDetail,omitnil,omitempty" name:"ReserveDetail"`

	// <p>分拆项用量/时长占比：分拆项用量（时长）占比，分拆项用量（时长）/ 拆分前合计用量（时长）</p>
	SplitRatio *string `json:"SplitRatio,omitnil,omitempty" name:"SplitRatio"`

	// <p>组件原价，单位为元</p><p>组件原价：原价 = 组件刊例价 * 组件用量 * 使用时长（如客户享受一口价/合同价则默认不展示，退费类场景也默认不展示），指定价模式，单位为元</p>
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`

	// <p>预留实例抵扣时长：本产品或服务使用预留实例抵扣的使用时长</p>
	RITimeSpan *string `json:"RITimeSpan,omitnil,omitempty" name:"RITimeSpan"`

	// <p>预留实例抵扣原价，单位为元</p><p>预留实例抵扣原价：本产品或服务使用预留实例抵扣的组件原价金额，单位为元</p>
	RICost *string `json:"RICost,omitnil,omitempty" name:"RICost"`

	// <p>节省计划抵扣原价，单位为元</p><p>节省计划抵扣原价：节省计划抵扣原价 = 节省计划包抵扣面值 / 节省计划抵扣率，单位为元</p>
	SPCost *string `json:"SPCost,omitnil,omitempty" name:"SPCost"`

	// <p>折扣率：本资源享受的折扣率（如客户享受一口价/合同价则默认不展示，退费场景也默认不展示）</p>
	Discount *string `json:"Discount,omitnil,omitempty" name:"Discount"`

	// <p>混合折扣率：综合各类折扣抵扣信息后的最终折扣率，混合折扣率=优惠后总价/原价</p>
	BlendedDiscount *string `json:"BlendedDiscount,omitnil,omitempty" name:"BlendedDiscount"`

	// <p>优惠后总价，单位为元</p><p>优惠后总价：优惠后总价 =（原价 - 预留实例抵扣原价 - 节省计划抵扣原价）* 折扣率，单位为元</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// <p>现金账户支出(元)：通过现金账户支付的金额</p>
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// <p>代金券支出(元)：使用各类优惠券（如代金券、现金券等）支付的金额</p>
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// <p>赠送账户支出(元)：使用赠送金支付的金额</p>
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// <p>分成账户支出(元)：通过分成金账户支付的金额</p>
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// <p>分账标签：资源绑定的标签</p>
	Tag []*BillTag `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>国内国际编码</p>
	RegionType *string `json:"RegionType,omitnil,omitempty" name:"RegionType"`

	// <p>国内国际：资源所属区域类型（国内、国际）</p>
	RegionTypeName *string `json:"RegionTypeName,omitnil,omitempty" name:"RegionTypeName"`

	// <p>组件名称编码</p>
	ItemCode *string `json:"ItemCode,omitnil,omitempty" name:"ItemCode"`

	// <p>组件名称：用户购买的产品或服务，所包含的具体组件</p>
	ItemCodeName *string `json:"ItemCodeName,omitnil,omitempty" name:"ItemCodeName"`

	// <p>关联单据ID：和本笔交易关联单据ID，如退费订单对应的原新购订单等</p>
	AssociatedOrder *string `json:"AssociatedOrder,omitnil,omitempty" name:"AssociatedOrder"`

	// <p>价格属性：该组件除单价、时长外的其他影响折扣定价的属性信息</p>
	PriceInfo []*string `json:"PriceInfo,omitnil,omitempty" name:"PriceInfo"`

	// <p>计算规则说明：特殊交易类型计费结算的详细计算说明，如退费及变配</p>
	Formula *string `json:"Formula,omitnil,omitempty" name:"Formula"`

	// <p>计费规则：各产品详细的计费规则官网说明链接</p>
	FormulaUrl *string `json:"FormulaUrl,omitnil,omitempty" name:"FormulaUrl"`

	// <p>原始用量/时长：组件被资源包抵扣前的原始用量<br>（目前仅实时音视频、弹性微服务、云呼叫中心及专属可用区产品支持该信息外显，其他产品尚在接入中）</p>
	RealTotalMeasure *string `json:"RealTotalMeasure,omitnil,omitempty" name:"RealTotalMeasure"`

	// <p>抵扣用量/时长（含资源包）：组件被资源包抵扣的用量<br>（目前仅实时音视频、弹性微服务、云呼叫中心及专属可用区产品支持该信息外显，其他产品尚在接入中）</p>
	DeductedMeasure *string `json:"DeductedMeasure,omitnil,omitempty" name:"DeductedMeasure"`

	// <p>配置描述：资源配置规格信息</p>
	ComponentConfig *string `json:"ComponentConfig,omitnil,omitempty" name:"ComponentConfig"`

	// <p>费用归集类型：费用来源类型，分摊、归集、未分配<br>0 - 分摊<br>1 - 归集<br>2 - 未分配</p>
	AllocationType *uint64 `json:"AllocationType,omitnil,omitempty" name:"AllocationType"`

	// <p>当前消费项的优惠对象，例如：官网折扣、用户折扣、活动折扣。</p>
	DiscountObject *string `json:"DiscountObject,omitnil,omitempty" name:"DiscountObject"`

	// <p>当前消费项的优惠类型，例如：折扣、合同价。</p>
	DiscountType *string `json:"DiscountType,omitnil,omitempty" name:"DiscountType"`

	// <p>对优惠类型的补充描述，例如：商务折扣8折，则优惠类型为“折扣”，优惠内容为“0.8”。</p>
	DiscountContent *string `json:"DiscountContent,omitnil,omitempty" name:"DiscountContent"`

	// <p>节省计划抵扣金额，单位为元</p><p>节省计划抵扣金额：本产品或服务使用节省计划包抵扣的面值金额，单位为元</p>
	SPDeduction *string `json:"SPDeduction,omitnil,omitempty" name:"SPDeduction"`

	// <p>节省计划抵扣率</p><p>节省计划抵扣率：节省计划包抵扣面值占节省计划抵扣组件原价的比例</p>
	SPDeductionRate *string `json:"SPDeductionRate,omitnil,omitempty" name:"SPDeductionRate"`

	// <p>账单月</p>
	BillMonth *string `json:"BillMonth,omitnil,omitempty" name:"BillMonth"`
}

type AllocationMonthOverviewDetail struct {
	// <p>归集现金支付金额，单位为元</p><p>归集费用(现金)：基于归集规则直接归集到分账单元的现金</p>
	GatherCashPayAmount *string `json:"GatherCashPayAmount,omitnil,omitempty" name:"GatherCashPayAmount"`

	// 归集费用(优惠券)：基于归集规则直接归集到分账单元的资源优惠券
	GatherVoucherPayAmount *string `json:"GatherVoucherPayAmount,omitnil,omitempty" name:"GatherVoucherPayAmount"`

	// 归集费用(赠送金)：基于归集规则直接归集到分账单元的资源赠送金
	GatherIncentivePayAmount *string `json:"GatherIncentivePayAmount,omitnil,omitempty" name:"GatherIncentivePayAmount"`

	// 归集费用(分成金)：基于归集规则直接归集到分账单元的资源分成金
	GatherTransferPayAmount *string `json:"GatherTransferPayAmount,omitnil,omitempty" name:"GatherTransferPayAmount"`

	// 分摊费用(现金)：基于分摊规则分摊到分账单元的资源现金
	AllocateCashPayAmount *string `json:"AllocateCashPayAmount,omitnil,omitempty" name:"AllocateCashPayAmount"`

	// 分摊费用(优惠券)：基于分摊规则分摊到分账单元的资源优惠券
	AllocateVoucherPayAmount *string `json:"AllocateVoucherPayAmount,omitnil,omitempty" name:"AllocateVoucherPayAmount"`

	// 分摊费用(赠送金)：基于分摊规则分摊到分账单元的资源赠送金
	AllocateIncentivePayAmount *string `json:"AllocateIncentivePayAmount,omitnil,omitempty" name:"AllocateIncentivePayAmount"`

	// 分摊费用(分成金)：基于分摊规则分摊到分账单元的资源分成金
	AllocateTransferPayAmount *string `json:"AllocateTransferPayAmount,omitnil,omitempty" name:"AllocateTransferPayAmount"`

	// 合计费用(现金)：分账单元总费用，归集费用(现金) + 分摊费用(现金)
	TotalCashPayAmount *string `json:"TotalCashPayAmount,omitnil,omitempty" name:"TotalCashPayAmount"`

	// 合计费用(优惠券)：分账单元总费用，归集费用(优惠券) + 分摊费用(优惠券)
	TotalVoucherPayAmount *string `json:"TotalVoucherPayAmount,omitnil,omitempty" name:"TotalVoucherPayAmount"`

	// 合计费用(赠送金)：分账单元总费用，归集费用(赠送金) + 分摊费用(赠送金)
	TotalIncentivePayAmount *string `json:"TotalIncentivePayAmount,omitnil,omitempty" name:"TotalIncentivePayAmount"`

	// <p>转账支付总额，单位为元</p><p>合计费用(分成金)：分账单元总费用，归集费用(分成金)+分摊费用(分成金)</p>
	TotalTransferPayAmount *string `json:"TotalTransferPayAmount,omitnil,omitempty" name:"TotalTransferPayAmount"`

	// <p>归集实际成本，单位为元</p><p>归集费用(折后总额)：基于归集规则直接归集到分账单元的资源优惠后总价</p>
	GatherRealCost *string `json:"GatherRealCost,omitnil,omitempty" name:"GatherRealCost"`

	// <p>分摊实际成本，单位为元</p><p>分摊费用(折后总额)：基于分摊规则分摊到分账单元的资源优惠后总价</p>
	AllocateRealCost *string `json:"AllocateRealCost,omitnil,omitempty" name:"AllocateRealCost"`

	// <p>优惠后总价，单位为元</p><p>合计费用(折后总额)：分账单元总费用，归集费用(折后总额) + 分摊费用(折后总额)</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 占比(折后总额)：本分账单元合计费用(折后总额)/合计费用(折后总额)*100%
	Ratio *string `json:"Ratio,omitnil,omitempty" name:"Ratio"`

	// 环比(折后总额)：[本月分账单元合计费用(折后总额) - 上月分账单元合计费用(折后总额)] / 上月分账单元合计费用(折后总额) * 100%
	Trend *string `json:"Trend,omitnil,omitempty" name:"Trend"`

	// 环比箭头
	// upward -上升
	// downward - 下降
	// none - 平稳
	TrendType *string `json:"TrendType,omitnil,omitempty" name:"TrendType"`
}

type AllocationOverviewDetail struct {
	// 分账单元唯一标识
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// 分账单元名称
	TreeNodeUniqKeyName *string `json:"TreeNodeUniqKeyName,omitnil,omitempty" name:"TreeNodeUniqKeyName"`

	// 日期：结算日期
	BillDate *string `json:"BillDate,omitnil,omitempty" name:"BillDate"`

	// 归集费用(现金)：基于归集规则直接归集到分账单元的现金
	GatherCashPayAmount *string `json:"GatherCashPayAmount,omitnil,omitempty" name:"GatherCashPayAmount"`

	// 归集费用(优惠券)：基于归集规则直接归集到分账单元的资源优惠券
	GatherVoucherPayAmount *string `json:"GatherVoucherPayAmount,omitnil,omitempty" name:"GatherVoucherPayAmount"`

	// 归集费用(赠送金)：基于归集规则直接归集到分账单元的资源赠送金
	GatherIncentivePayAmount *string `json:"GatherIncentivePayAmount,omitnil,omitempty" name:"GatherIncentivePayAmount"`

	// 归集费用(分成金)：基于归集规则直接归集到分账单元的资源分成金
	GatherTransferPayAmount *string `json:"GatherTransferPayAmount,omitnil,omitempty" name:"GatherTransferPayAmount"`

	// 分摊费用(现金)：基于分摊规则分摊到分账单元的资源现金
	AllocateCashPayAmount *string `json:"AllocateCashPayAmount,omitnil,omitempty" name:"AllocateCashPayAmount"`

	// 分摊费用(优惠券)：基于分摊规则分摊到分账单元的资源优惠券
	AllocateVoucherPayAmount *string `json:"AllocateVoucherPayAmount,omitnil,omitempty" name:"AllocateVoucherPayAmount"`

	// 分摊费用(赠送金)：基于分摊规则分摊到分账单元的资源赠送金
	AllocateIncentivePayAmount *string `json:"AllocateIncentivePayAmount,omitnil,omitempty" name:"AllocateIncentivePayAmount"`

	// 分摊费用(分成金)：基于分摊规则分摊到分账单元的资源分成金
	AllocateTransferPayAmount *string `json:"AllocateTransferPayAmount,omitnil,omitempty" name:"AllocateTransferPayAmount"`

	// <p>现金支付总额，单位为元</p><p>合计费用(现金)：分账单元总费用，归集费用(现金) + 分摊费用(现金)</p>
	TotalCashPayAmount *string `json:"TotalCashPayAmount,omitnil,omitempty" name:"TotalCashPayAmount"`

	// <p>代金券支付总额，单位为元</p><p>合计费用(优惠券)：分账单元总费用，归集费用(优惠券) + 分摊费用(优惠券)</p>
	TotalVoucherPayAmount *string `json:"TotalVoucherPayAmount,omitnil,omitempty" name:"TotalVoucherPayAmount"`

	// 合计费用(赠送金)：分账单元总费用，归集费用(赠送金) + 分摊费用(赠送金)
	TotalIncentivePayAmount *string `json:"TotalIncentivePayAmount,omitnil,omitempty" name:"TotalIncentivePayAmount"`

	// 合计费用(分成金)：分账单元总费用，归集费用(分成金)+分摊费用(分成金)
	TotalTransferPayAmount *string `json:"TotalTransferPayAmount,omitnil,omitempty" name:"TotalTransferPayAmount"`

	// <p>归集实际成本，单位为元</p><p>归集费用(折后总额)：基于归集规则直接归集到分账单元的资源优惠后总价</p>
	GatherRealCost *string `json:"GatherRealCost,omitnil,omitempty" name:"GatherRealCost"`

	// <p>分摊实际成本，单位为元</p><p>分摊费用(折后总额)：基于分摊规则分摊到分账单元的资源优惠后总价</p>
	AllocateRealCost *string `json:"AllocateRealCost,omitnil,omitempty" name:"AllocateRealCost"`

	// <p>优惠后总价，单位为元</p><p>合计费用(折后总额)：分账单元总费用，归集费用(折后总额) + 分摊费用(折后总额)</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 占比(折后总额)：本分账单元合计费用(折后总额)/合计费用(折后总额)*100%
	Ratio *string `json:"Ratio,omitnil,omitempty" name:"Ratio"`

	// 环比(折后总额)：[本月分账单元合计费用(折后总额) - 上月分账单元合计费用(折后总额)] / 上月分账单元合计费用(折后总额) * 100%
	Trend *string `json:"Trend,omitnil,omitempty" name:"Trend"`

	// 环比箭头
	// upward -上升
	// downward - 下降
	// none - 平稳
	TrendType *string `json:"TrendType,omitnil,omitempty" name:"TrendType"`
}

type AllocationOverviewNode struct {
	// 分账单元ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 分账单元名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分账单元唯一标识
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// 分账单元包含规则标志
	// 0 - 不存在规则
	// 1 - 同时存在归集规则和公摊规则
	// 2 - 仅存在归集规则
	// 3 - 仅存在公摊规则
	Symbol *uint64 `json:"Symbol,omitnil,omitempty" name:"Symbol"`

	// 子单元月概览详情
	Children []*AllocationOverviewNode `json:"Children,omitnil,omitempty" name:"Children"`

	// 分账账单月概览金额明细
	Detail *AllocationMonthOverviewDetail `json:"Detail,omitnil,omitempty" name:"Detail"`
}

type AllocationOverviewTotal struct {
	// <p>优惠后总价，单位为元</p><p>总费用：现金费用合计+分成金费用合计+赠送金费用合计+优惠券费用合计</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// <p>现金支付金额，单位为元</p><p>现金： 现金费用合计</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// <p>激励支付金额，单位为元</p><p>赠送金：赠送金费用合计</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// <p>代金券支付金额，单位为元</p><p>优惠券：优惠券费用合计</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// <p>分成金支付金额，单位为元</p><p>分成金：分成金费用合计</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`
}

type AllocationRationExpression struct {
	// 公摊规则所属分账单元ID
	NodeId *uint64 `json:"NodeId,omitnil,omitempty" name:"NodeId"`

	// 分账单元所占公摊比例，按占比分摊传0
	Ratio *float64 `json:"Ratio,omitnil,omitempty" name:"Ratio"`
}

type AllocationRule struct {
	// 公摊规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 公摊规则名称
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`
}

type AllocationRuleExpression struct {
	// RuleKey：分账维度
	// 枚举值：
	// ownerUin - 使用者UIN,
	// operateUin - 操作者UIN,
	// businessCode - 产品一层编码,
	// productCode - 产品二层编码,
	// itemCode - 产品四层编码,
	// projectId - 项目ID,
	// regionId - 地域ID,
	// resourceId - 资源ID,
	// tag - 标签键值对,
	// payMode - 计费模式,
	// instanceType - 实例类型,
	// actionType - 交易类型
	RuleKey *string `json:"RuleKey,omitnil,omitempty" name:"RuleKey"`

	// <p>操作符</p><p>分账维度规则<br>枚举值：<br>in - 是<br>not in - 不是</p>
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// 分账维度值，例如当RuleKey为businessCode时，["p_cbs","p_sqlserver"]表示产品一层是"p_cbs","p_sqlserver"的费用
	RuleValue []*string `json:"RuleValue,omitnil,omitempty" name:"RuleValue"`

	// 分账逻辑连接词，枚举值如下：
	// and - 且
	// or - 或
	Connectors *string `json:"Connectors,omitnil,omitempty" name:"Connectors"`

	// 嵌套规则
	Children []*AllocationRuleExpression `json:"Children,omitnil,omitempty" name:"Children"`
}

type AllocationRuleOverview struct {
	// 公摊规则ID
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 公摊规则名称
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// 公摊策略类型
	// 枚举值：
	// 1 - 自定义分摊占比 
	// 2 - 等比分摊 
	// 3 - 按占比分摊
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 公摊规则最后更新时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 分账单元概览
	AllocationNode []*AllocationUnit `json:"AllocationNode,omitnil,omitempty" name:"AllocationNode"`
}

type AllocationRulesSummary struct {
	// 新增公摊规则名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 公摊策略类型，枚举值如下：
	// 1 - 自定义分摊占比 
	// 2 - 等比分摊
	// 3 - 按占比分摊
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// 公摊规则表达式
	RuleDetail *AllocationRuleExpression `json:"RuleDetail,omitnil,omitempty" name:"RuleDetail"`

	// 公摊比例表达式，按占比分摊不传
	RatioDetail []*AllocationRationExpression `json:"RatioDetail,omitnil,omitempty" name:"RatioDetail"`
}

type AllocationStat struct {
	// 费用平均信息
	Average *AllocationAverageData `json:"Average,omitnil,omitempty" name:"Average"`
}

type AllocationSummaryByBusiness struct {
	// 分账单元唯一标识
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// 分账单元名称
	TreeNodeUniqKeyName *string `json:"TreeNodeUniqKeyName,omitnil,omitempty" name:"TreeNodeUniqKeyName"`

	// 日期：结算日期
	BillDate *string `json:"BillDate,omitnil,omitempty" name:"BillDate"`

	// 归集费用(现金)：基于归集规则直接归集到分账单元的现金
	GatherCashPayAmount *string `json:"GatherCashPayAmount,omitnil,omitempty" name:"GatherCashPayAmount"`

	// 归集费用(优惠券)：基于归集规则直接归集到分账单元的资源优惠券
	GatherVoucherPayAmount *string `json:"GatherVoucherPayAmount,omitnil,omitempty" name:"GatherVoucherPayAmount"`

	// 归集费用(赠送金)：基于归集规则直接归集到分账单元的资源赠送金
	GatherIncentivePayAmount *string `json:"GatherIncentivePayAmount,omitnil,omitempty" name:"GatherIncentivePayAmount"`

	// 归集费用(分成金)：基于归集规则直接归集到分账单元的资源分成金
	GatherTransferPayAmount *string `json:"GatherTransferPayAmount,omitnil,omitempty" name:"GatherTransferPayAmount"`

	// 分摊费用(现金)：基于分摊规则分摊到分账单元的资源现金
	AllocateCashPayAmount *string `json:"AllocateCashPayAmount,omitnil,omitempty" name:"AllocateCashPayAmount"`

	// 分摊费用(优惠券)：基于分摊规则分摊到分账单元的资源优惠券
	AllocateVoucherPayAmount *string `json:"AllocateVoucherPayAmount,omitnil,omitempty" name:"AllocateVoucherPayAmount"`

	// 分摊费用(赠送金)：基于分摊规则分摊到分账单元的资源赠送金
	AllocateIncentivePayAmount *string `json:"AllocateIncentivePayAmount,omitnil,omitempty" name:"AllocateIncentivePayAmount"`

	// 分摊费用(分成金)：基于分摊规则分摊到分账单元的资源分成金
	AllocateTransferPayAmount *string `json:"AllocateTransferPayAmount,omitnil,omitempty" name:"AllocateTransferPayAmount"`

	// 合计费用(现金)：分账单元总费用，归集费用(现金) + 分摊费用(现金)
	TotalCashPayAmount *string `json:"TotalCashPayAmount,omitnil,omitempty" name:"TotalCashPayAmount"`

	// 合计费用(优惠券)：分账单元总费用，归集费用(优惠券) + 分摊费用(优惠券)
	TotalVoucherPayAmount *string `json:"TotalVoucherPayAmount,omitnil,omitempty" name:"TotalVoucherPayAmount"`

	// 合计费用(赠送金)：分账单元总费用，归集费用(赠送金) + 分摊费用(赠送金)
	TotalIncentivePayAmount *string `json:"TotalIncentivePayAmount,omitnil,omitempty" name:"TotalIncentivePayAmount"`

	// 合计费用(分成金)：分账单元总费用，归集费用(分成金)+分摊费用(分成金)
	TotalTransferPayAmount *string `json:"TotalTransferPayAmount,omitnil,omitempty" name:"TotalTransferPayAmount"`

	// 归集费用(折后总额)：基于归集规则直接归集到分账单元的资源优惠后总价
	GatherRealCost *string `json:"GatherRealCost,omitnil,omitempty" name:"GatherRealCost"`

	// 分摊费用(折后总额)：基于分摊规则分摊到分账单元的资源优惠后总价
	AllocateRealCost *string `json:"AllocateRealCost,omitnil,omitempty" name:"AllocateRealCost"`

	// <p>优惠后总价，单位为元</p><p>合计费用(折后总额)：分账单元总费用，归集费用(折后总额) + 分摊费用(折后总额)</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 占比(折后总额)：本分账单元合计费用(折后总额)/合计费用(折后总额)*100%
	Ratio *string `json:"Ratio,omitnil,omitempty" name:"Ratio"`

	// 环比(折后总额)：[本月分账单元合计费用(折后总额) - 上月分账单元合计费用(折后总额)] / 上月分账单元合计费用(折后总额) * 100%
	Trend *string `json:"Trend,omitnil,omitempty" name:"Trend"`

	// 环比箭头
	// upward -上升
	// downward - 下降
	// none - 平稳
	TrendType *string `json:"TrendType,omitnil,omitempty" name:"TrendType"`

	// 产品编码
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// 产品名称：用户所采购的各类云产品
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// <p>组件原价，单位为元</p><p>组件原价：原价 = 组件刊例价 * 组件用量 * 使用时长（如客户享受一口价/合同价则默认不展示，退费类场景也默认不展示），指定价模式</p>
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`

	// <p>预留实例抵扣原价，单位为元</p><p>预留实例抵扣原价：本产品或服务使用预留实例抵扣的组件原价金额</p>
	RICost *string `json:"RICost,omitnil,omitempty" name:"RICost"`

	// <p>节省计划抵扣原价，单位为元</p><p>节省计划抵扣原价：节省计划抵扣原价 = 节省计划包抵扣面值 / 节省计划抵扣率</p>
	SPCost *string `json:"SPCost,omitnil,omitempty" name:"SPCost"`

	// 现金账户支出(元)：通过现金账户支付的金额
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// 代金券支出(元)：使用各类优惠券（如代金券、现金券等）支付的金额
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// 赠送账户支出(元)：使用赠送金支付的金额
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// 分成账户支出(元)：通过分成金账户支付的金额
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// <p>分摊后实际总价，单位为元</p><p>优惠后总价：优惠后总价 =（原价 - 预留实例抵扣原价 - 节省计划抵扣原价）* 折扣率</p>
	AllocationRealTotalCost *string `json:"AllocationRealTotalCost,omitnil,omitempty" name:"AllocationRealTotalCost"`
}

type AllocationSummaryByItem struct {
	// 分账单元唯一标识
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// 分账单元名称
	TreeNodeUniqKeyName *string `json:"TreeNodeUniqKeyName,omitnil,omitempty" name:"TreeNodeUniqKeyName"`

	// 日期：结算日期
	BillDate *string `json:"BillDate,omitnil,omitempty" name:"BillDate"`

	// 支付者 UIN：支付者的账号 ID，账号 ID 是用户在腾讯云的唯一账号标识
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// 使用者 UIN：实际使用资源的账号 ID
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// 操作者 UIN：操作者账号 ID（预付费资源下单或后付费操作开通资源账号的ID或者角色 ID）
	OperateUin *string `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// 计费模式编码
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 计费模式：资源的计费模式，区分为包年包月和按量计费
	PayModeName *string `json:"PayModeName,omitnil,omitempty" name:"PayModeName"`

	// 交易类型编码
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 交易类型：明细交易类型
	ActionTypeName *string `json:"ActionTypeName,omitnil,omitempty" name:"ActionTypeName"`

	// 产品编码
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// 产品名称：用户所采购的各类云产品
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// 子产品编码
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 子产品名称：用户采购的具体产品细分类型
	ProductCodeName *string `json:"ProductCodeName,omitnil,omitempty" name:"ProductCodeName"`

	// 地域ID
	RegionId *uint64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// 地域名称：资源所属地域
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// 可用区ID
	ZoneId *uint64 `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// 可用区：资源所属可用区
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// 实例类型编码
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 实例类型：购买的产品服务对应的实例类型，包括资源包、RI、SP、竞价实例。常规实例默认展示“-”
	InstanceTypeName *string `json:"InstanceTypeName,omitnil,omitempty" name:"InstanceTypeName"`

	// 资源ID：不同产品因资源形态不同，资源内容不完全相同，如云服务器 CVM 为对应的实例 ID； 若该产品被分拆，则展示产品分拆后的分拆项 ID，如 COS 桶 ID，CDN 域名
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 实例名称：用户在控制台为资源设置的名称，如未设置默认为空；若该产品被分拆，则展示分拆产品分拆后的分拆项资源别名
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// 分账标签：资源绑定的标签
	Tag []*BillTag `json:"Tag,omitnil,omitempty" name:"Tag"`

	// 项目ID
	ProjectId *uint64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 项目名称：资源归属的项目，用户在控制台给资源自主分配项目，未分配则是默认项目
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// 费用归集类型：费用来源类型，分摊、归集、未分配
	// 0 - 分摊
	// 1 - 归集
	// -1 - 未分配
	AllocationType *int64 `json:"AllocationType,omitnil,omitempty" name:"AllocationType"`

	// <p>组件原价，单位为元</p><p>组件原价：原价 = 组件刊例价 * 组件用量 * 使用时长（如客户享受一口价/合同价则默认不展示，退费类场景也默认不展示），指定价模式</p>
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`

	// 预留实例抵扣时长：本产品或服务使用预留实例抵扣的使用时长
	RiTimeSpan *string `json:"RiTimeSpan,omitnil,omitempty" name:"RiTimeSpan"`

	// <p>预留实例抵扣原价，单位为元</p><p>预留实例抵扣原价：本产品或服务使用预留实例抵扣的组件原价金额</p>
	RiCost *string `json:"RiCost,omitnil,omitempty" name:"RiCost"`

	// <p>优惠后总价，单位为元</p><p>优惠后总价：优惠后总价 =（原价 - 预留实例抵扣原价 - 节省计划抵扣原价）* 折扣率</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 现金账户支出(元)：通过现金账户支付的金额
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// 代金券支出(元)：使用各类优惠券（如代金券、现金券等）支付的金额
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// 赠送账户支出(元)：使用赠送金支付的金额
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// 分成账户支出(元)：通过分成金账户支付的金额
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// 组件名称编码
	ItemCode *string `json:"ItemCode,omitnil,omitempty" name:"ItemCode"`

	// 组件名称：用户购买的产品或服务，所包含的具体组件
	ItemCodeName *string `json:"ItemCodeName,omitnil,omitempty" name:"ItemCodeName"`

	// 组件类型编码
	ComponentCode *string `json:"ComponentCode,omitnil,omitempty" name:"ComponentCode"`

	// 组件类型：用户购买的产品或服务对应的组件大类
	ComponentCodeName *string `json:"ComponentCodeName,omitnil,omitempty" name:"ComponentCodeName"`

	// 分拆项 ID：涉及分拆产品的分拆后的分拆项 ID，如 COS 桶 ID，CDN 域名
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: SplitItemId is deprecated.
	SplitItemId *string `json:"SplitItemId,omitnil,omitempty" name:"SplitItemId"`

	// 分拆项名称：涉及分拆产品的分拆后的分拆项
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: SplitItemName is deprecated.
	SplitItemName *string `json:"SplitItemName,omitnil,omitempty" name:"SplitItemName"`

	// 开始使用时间：产品服务开始使用时间
	FeeBeginTime *string `json:"FeeBeginTime,omitnil,omitempty" name:"FeeBeginTime"`

	// 结束使用时间：产品服务结束使用时间
	FeeEndTime *string `json:"FeeEndTime,omitnil,omitempty" name:"FeeEndTime"`

	// <p>节省计划抵扣原价，单位为元</p><p>节省计划抵扣原价：节省计划抵扣原价 = 节省计划包抵扣面值 / 节省计划抵扣率</p>
	SPCost *string `json:"SPCost,omitnil,omitempty" name:"SPCost"`

	// 国内国际编码
	RegionType *string `json:"RegionType,omitnil,omitempty" name:"RegionType"`

	// 国内国际：资源所属区域类型（国内、国际）
	RegionTypeName *string `json:"RegionTypeName,omitnil,omitempty" name:"RegionTypeName"`

	// 组件刊例价：组件的官网原始单价（如客户享受一口价/合同价则默认不展示）
	SinglePrice *string `json:"SinglePrice,omitnil,omitempty" name:"SinglePrice"`

	// 组件单价：组件的折后单价，组件单价 = 刊例价 * 折扣
	ContractPrice *string `json:"ContractPrice,omitnil,omitempty" name:"ContractPrice"`

	// 组件价格单位：组件价格的单位，单位构成：元/用量单位/时长单位
	SinglePriceUnit *string `json:"SinglePriceUnit,omitnil,omitempty" name:"SinglePriceUnit"`

	// 组件用量：该组件实际结算用量，组件用量=组件原始用量-抵扣用量（含资源包）
	UsedAmount *string `json:"UsedAmount,omitnil,omitempty" name:"UsedAmount"`

	// 组件用量单位：组件用量对应的单位
	UsedAmountUnit *string `json:"UsedAmountUnit,omitnil,omitempty" name:"UsedAmountUnit"`

	// 使用时长：资源使用的时长，组件用量=组件原始使用时长-抵扣时长（含资源包）
	TimeSpan *string `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// 时长单位：资源使用时长的单位
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// 备注属性（实例配置）：其他备注信息，如预留实例的预留实例类型和交易类型、CCN 产品的两端地域信息
	ReserveDetail *string `json:"ReserveDetail,omitnil,omitempty" name:"ReserveDetail"`

	// 原始用量/时长：组件被资源包抵扣前的原始用量
	// （目前仅实时音视频、弹性微服务、云呼叫中心及专属可用区产品支持该信息外显，其他产品尚在接入中）
	RealTotalMeasure *string `json:"RealTotalMeasure,omitnil,omitempty" name:"RealTotalMeasure"`

	// 抵扣用量/时长（含资源包）：组件被资源包抵扣的用量
	// （目前仅实时音视频、弹性微服务、云呼叫中心及专属可用区产品支持该信息外显，其他产品尚在接入中）
	DeductedMeasure *string `json:"DeductedMeasure,omitnil,omitempty" name:"DeductedMeasure"`

	// 折扣率：本资源享受的折扣率（如客户享受一口价/合同价则默认不展示，退费场景也默认不展示）
	Discount *string `json:"Discount,omitnil,omitempty" name:"Discount"`

	// 混合折扣率：综合各类折扣抵扣信息后的最终折扣率，混合折扣率=优惠后总价/原价
	BlendedDiscount *string `json:"BlendedDiscount,omitnil,omitempty" name:"BlendedDiscount"`

	// <p>价格属性：该组件除单价、时长外的其他影响折扣定价的属性信息</p>
	PriceInfo []*string `json:"PriceInfo,omitnil,omitempty" name:"PriceInfo"`

	// 计算规则说明：特殊交易类型计费结算的详细计算说明，如退费及变配
	Formula *string `json:"Formula,omitnil,omitempty" name:"Formula"`

	// 计费规则：各产品详细的计费规则官网说明链接
	FormulaUrl *string `json:"FormulaUrl,omitnil,omitempty" name:"FormulaUrl"`

	// 配置描述：资源配置规格信息
	ComponentConfig *string `json:"ComponentConfig,omitnil,omitempty" name:"ComponentConfig"`

	// <p>节省计划抵扣金额</p>
	SPDeduction *string `json:"SPDeduction,omitnil,omitempty" name:"SPDeduction"`

	// 节省计划抵扣率：节省计划可用余额额度范围内，节省计划对于此组件打的折扣率
	SPDeductionRate *string `json:"SPDeductionRate,omitnil,omitempty" name:"SPDeductionRate"`

	// <p>关联单据ID</p>
	AssociatedOrder *string `json:"AssociatedOrder,omitnil,omitempty" name:"AssociatedOrder"`

	// 当前消费项的优惠对象，例如：官网折扣、用户折扣、活动折扣。
	DiscountObject *string `json:"DiscountObject,omitnil,omitempty" name:"DiscountObject"`

	// 当前消费项的优惠类型，例如：折扣、合同价。
	DiscountType *string `json:"DiscountType,omitnil,omitempty" name:"DiscountType"`

	// 对优惠类型的补充描述，例如：商务折扣8折，则优惠类型为“折扣”，优惠内容为“0.8”。
	DiscountContent *string `json:"DiscountContent,omitnil,omitempty" name:"DiscountContent"`

	// 账单月
	BillMonth *string `json:"BillMonth,omitnil,omitempty" name:"BillMonth"`
}

type AllocationSummaryByResource struct {
	// 分账单元唯一标识
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// 分账单元名称
	TreeNodeUniqKeyName *string `json:"TreeNodeUniqKeyName,omitnil,omitempty" name:"TreeNodeUniqKeyName"`

	// 日期：结算日期
	BillDate *string `json:"BillDate,omitnil,omitempty" name:"BillDate"`

	// 支付者 UIN：支付者的账号 ID，账号 ID 是用户在腾讯云的唯一账号标识
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// 使用者 UIN：实际使用资源的账号 ID
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// 操作者 UIN：操作者账号 ID（预付费资源下单或后付费操作开通资源账号的ID或者角色 ID）
	OperateUin *string `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// 计费模式编码
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 计费模式：资源的计费模式，区分为包年包月和按量计费
	PayModeName *string `json:"PayModeName,omitnil,omitempty" name:"PayModeName"`

	// 交易类型编码
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 交易类型：明细交易类型
	ActionTypeName *string `json:"ActionTypeName,omitnil,omitempty" name:"ActionTypeName"`

	// 产品编码
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// 产品名称：用户所采购的各类云产品
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// 子产品编码
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 子产品名称：用户采购的具体产品细分类型
	ProductCodeName *string `json:"ProductCodeName,omitnil,omitempty" name:"ProductCodeName"`

	// 地域ID
	RegionId *uint64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// 地域名称：资源所属地域
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// 可用区ID
	ZoneId *uint64 `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// 可用区：资源所属可用区
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// 实例类型编码
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 实例类型：购买的产品服务对应的实例类型，包括资源包、RI、SP、竞价实例。常规实例默认展示“-”
	InstanceTypeName *string `json:"InstanceTypeName,omitnil,omitempty" name:"InstanceTypeName"`

	// 资源ID：不同产品因资源形态不同，资源内容不完全相同，如云服务器 CVM 为对应的实例 ID； 若该产品被分拆，则展示产品分拆后的分拆项 ID，如 COS 桶 ID，CDN 域名
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 实例名称：用户在控制台为资源设置的名称，如未设置默认为空；若该产品被分拆，则展示分拆产品分拆后的分拆项资源别名
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// 分账标签：资源绑定的标签
	Tag []*BillTag `json:"Tag,omitnil,omitempty" name:"Tag"`

	// 项目ID
	ProjectId *uint64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 项目名称：资源归属的项目，用户在控制台给资源自主分配项目，未分配则是默认项目
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// 费用归集类型：费用来源类型，分摊、归集、未分配
	// 0 - 分摊 
	// 1 - 归集 
	// -1 -  未分配
	AllocationType *int64 `json:"AllocationType,omitnil,omitempty" name:"AllocationType"`

	// <p>组件原价，单位为元</p><p>组件原价：原价 = 组件刊例价 * 组件用量 * 使用时长（如客户享受一口价/合同价则默认不展示，退费类场景也默认不展示），指定价模式</p>
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`

	// 预留实例抵扣时长：本产品或服务使用预留实例抵扣的使用时长
	RiTimeSpan *string `json:"RiTimeSpan,omitnil,omitempty" name:"RiTimeSpan"`

	// <p>预留实例抵扣原价，单位为元</p><p>预留实例抵扣原价：本产品或服务使用预留实例抵扣的组件原价金额</p>
	RiCost *string `json:"RiCost,omitnil,omitempty" name:"RiCost"`

	// <p>优惠后总价，单位为元</p><p>优惠后总价：优惠后总价 =（原价 - 预留实例抵扣原价 - 节省计划抵扣原价）* 折扣率</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 现金账户支出(元)：通过现金账户支付的金额
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// 代金券支出(元)：使用各类优惠券（如代金券、现金券等）支付的金额
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// 赠送账户支出(元)：使用赠送金支付的金额
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// 分成账户支出(元)：通过分成金账户支付的金额
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// 分拆项 ID：涉及分拆产品的分拆后的分拆项 ID，如 COS 桶 ID，CDN 域名
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: SplitItemId is deprecated.
	SplitItemId *string `json:"SplitItemId,omitnil,omitempty" name:"SplitItemId"`

	// 分拆项名称：涉及分拆产品的分拆后的分拆项
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: SplitItemName is deprecated.
	SplitItemName *string `json:"SplitItemName,omitnil,omitempty" name:"SplitItemName"`

	// 开始使用时间：产品服务开始使用时间
	FeeBeginTime *string `json:"FeeBeginTime,omitnil,omitempty" name:"FeeBeginTime"`

	// 结束使用时间：产品服务结束使用时间
	FeeEndTime *string `json:"FeeEndTime,omitnil,omitempty" name:"FeeEndTime"`

	// <p>节省计划抵扣原价，单位为元</p><p>节省计划抵扣原价：节省计划抵扣原价 = 节省计划包抵扣面值 / 节省计划抵扣率</p>
	SPCost *string `json:"SPCost,omitnil,omitempty" name:"SPCost"`

	// 国内国际编码
	RegionType *string `json:"RegionType,omitnil,omitempty" name:"RegionType"`

	// 国内国际：资源所属区域类型（国内、国际）
	RegionTypeName *string `json:"RegionTypeName,omitnil,omitempty" name:"RegionTypeName"`

	// 配置描述：对应资源下各组件名称及用量（如组件为用量累加型计费则为合计用量）
	ComponentConfig *string `json:"ComponentConfig,omitnil,omitempty" name:"ComponentConfig"`

	// <p>节省计划抵扣金额</p>
	SPDeduction *string `json:"SPDeduction,omitnil,omitempty" name:"SPDeduction"`

	// 账单月
	BillMonth *string `json:"BillMonth,omitnil,omitempty" name:"BillMonth"`
}

type AllocationTree struct {
	// 分账单元ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 分账单元名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 分账单元唯一标识
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// 子树
	Children []*AllocationTree `json:"Children,omitnil,omitempty" name:"Children"`
}

type AllocationTreeNode struct {
	// <p>分账单元唯一标识</p>
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// 分账单元名称
	TreeNodeUniqKeyName *string `json:"TreeNodeUniqKeyName,omitnil,omitempty" name:"TreeNodeUniqKeyName"`
}

type AllocationUnit struct {
	// 分账单元ID
	NodeId *uint64 `json:"NodeId,omitnil,omitempty" name:"NodeId"`

	// 分账规则名称
	TreeNodeUniqKeyName *string `json:"TreeNodeUniqKeyName,omitnil,omitempty" name:"TreeNodeUniqKeyName"`
}

type AnalyseActionTypeDetail struct {
	// <p>交易类型code</p><p>枚举值：</p><ul><li>prepay_purchase： 包年包月新购</li><li>prepay_renew： 包年包月续费</li><li>prepay_modify： 包年包月配置变更</li><li>prepay_return： 包年包月退款</li><li>postpay_deduct_h： 按量计费小时结</li><li>postpay_deduct_d： 按量计费日结</li><li>postpay_deduct_m： 按量计费月结</li><li>offline_deduct： 线下项目扣费</li><li>online_deduct： 线下产品扣费</li><li>recon_deduct： 调账扣费</li><li>recon_increase： 调账补偿</li><li>postpay_deduct_s： 竞价实例小时结</li><li>recon_increase_f： 线下项目调账补偿</li><li>pre_to_post： 包年包月转按量</li><li>svp_hour_pay： 节省计划小时费用</li><li>recon_guarantee： 保底扣款</li><li>billVirtualId： 月度计费精度差异</li></ul>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>交易类型Name</p>
	ActionTypeName *string `json:"ActionTypeName,omitnil,omitempty" name:"ActionTypeName"`
}

type AnalyseAmountDetail struct {
	// 费用类型
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 是否展示
	Display *int64 `json:"Display,omitnil,omitempty" name:"Display"`
}

type AnalyseBusinessDetail struct {
	// 产品码code
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// 产品名称
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`
}

type AnalyseConditionDetail struct {
	// 产品
	Business []*AnalyseBusinessDetail `json:"Business,omitnil,omitempty" name:"Business"`

	// 项目
	Project []*AnalyseProjectDetail `json:"Project,omitnil,omitempty" name:"Project"`

	// 地域
	Region []*AnalyseRegionDetail `json:"Region,omitnil,omitempty" name:"Region"`

	// 计费模式
	PayMode []*AnalysePayModeDetail `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 交易类型
	ActionType []*AnalyseActionTypeDetail `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 可用区
	Zone []*AnalyseZoneDetail `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 资源所有者Uin
	OwnerUin []*AnalyseOwnerUinDetail `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// 费用类型
	Amount []*AnalyseAmountDetail `json:"Amount,omitnil,omitempty" name:"Amount"`
}

type AnalyseConditions struct {
	// <p>产品名称代码</p>
	BusinessCodes *string `json:"BusinessCodes,omitnil,omitempty" name:"BusinessCodes"`

	// <p>子产品名称代码</p>
	ProductCodes *string `json:"ProductCodes,omitnil,omitempty" name:"ProductCodes"`

	// <p>组件类型代码</p>
	ComponentCode *string `json:"ComponentCode,omitnil,omitempty" name:"ComponentCode"`

	// <p>可用区ID:资源所属可用区 ID</p><p>可通过控制台「地域与可用区」页面获取</p>
	ZoneIds *string `json:"ZoneIds,omitnil,omitempty" name:"ZoneIds"`

	// <p>地域 ID:资源所属地域 ID</p><p>可通过查询接口DescribeBillDetail的RegionId字段获取或控制台「地域与可用区」页面获取</p>
	RegionIds *string `json:"RegionIds,omitnil,omitempty" name:"RegionIds"`

	// <p>项目ID:资源所属项目ID</p>
	ProjectIds *string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>计费模式 prePay(表示包年包月)/postPay(表示按量计费)</p>
	PayModes *string `json:"PayModes,omitnil,omitempty" name:"PayModes"`

	// <p>交易类型，查询交易类型（请使用交易类型code入参）</p>
	ActionTypes *string `json:"ActionTypes,omitnil,omitempty" name:"ActionTypes"`

	// <p>分账标签</p>
	Tags *string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>费用类型，查询费用类型（请使用费用类型code入参）入参枚举如下</p><p>枚举值：</p><ul><li>cashPayAmount： 现金</li><li>incentivePayAmount： 赠送金</li><li>voucherPayAmount： 优惠券</li><li>transferPayAmount： 分成金</li></ul>
	FeeType *string `json:"FeeType,omitnil,omitempty" name:"FeeType"`

	// <p>查询成本分析数据的用户UIN</p>
	PayerUins *string `json:"PayerUins,omitnil,omitempty" name:"PayerUins"`

	// <p>使用资源的用户UIN</p>
	OwnerUins *string `json:"OwnerUins,omitnil,omitempty" name:"OwnerUins"`

	// <p>消耗类型，查询消耗类型（请使用消耗类型code入参）</p>
	ConsumptionTypes *string `json:"ConsumptionTypes,omitnil,omitempty" name:"ConsumptionTypes"`
}

type AnalyseDetail struct {
	// 时间
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 金额
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 日期明细金额
	TimeDetail []*AnalyseTimeDetail `json:"TimeDetail,omitnil,omitempty" name:"TimeDetail"`
}

type AnalyseHeaderDetail struct {
	// 表头日期
	HeadDetail []*AnalyseHeaderTimeDetail `json:"HeadDetail,omitnil,omitempty" name:"HeadDetail"`

	// 时间
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 总计
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`
}

type AnalyseHeaderTimeDetail struct {
	// 日期
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type AnalyseOwnerUinDetail struct {
	// 使用者uin
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`
}

type AnalysePayModeDetail struct {
	// <p>计费模式code</p><p>枚举值：</p><ul><li>prePay： 包年包月</li><li>postPay： 按量计费</li></ul>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>计费模式Name</p>
	PayModeName *string `json:"PayModeName,omitnil,omitempty" name:"PayModeName"`
}

type AnalyseProjectDetail struct {
	// 项目id
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>项目名称</p>
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`
}

type AnalyseRegionDetail struct {
	// 地域id
	RegionId *string `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// 地域名称
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`
}

type AnalyseTimeDetail struct {
	// 日期
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// 金额
	Money *string `json:"Money,omitnil,omitempty" name:"Money"`
}

type AnalyseZoneDetail struct {
	// 可用区id
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// 可用区Name
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`
}

type ApplicableProducts struct {
	// 适用商品名称，值为“全产品通用”或商品名称组成的string，以","分割。
	GoodsName *string `json:"GoodsName,omitnil,omitempty" name:"GoodsName"`

	// postPay后付费/prePay预付费/riPay预留实例/空字符串或者"*"表示全部模式。如GoodsName为多个商品名以","分割组成的string，而PayMode为"*"，表示每一件商品的模式都为"*"。
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`
}

type BillActionType struct {
	// 交易类型编码
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 交易类型：明细交易类型
	ActionTypeName *string `json:"ActionTypeName,omitnil,omitempty" name:"ActionTypeName"`
}

type BillBusiness struct {
	// 产品编码
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// 产品名称：用户所采购的各类云产品
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`
}

type BillBusinessLink struct {
	// 产品编码
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// 产品名称
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// 子产品
	Children []*BillProductLink `json:"Children,omitnil,omitempty" name:"Children"`
}

type BillComponent struct {
	// 组件类型编码
	ComponentCode *string `json:"ComponentCode,omitnil,omitempty" name:"ComponentCode"`

	// 组件类型：用户购买的产品或服务对应的组件大类
	ComponentCodeName *string `json:"ComponentCodeName,omitnil,omitempty" name:"ComponentCodeName"`
}

type BillDays struct {
	// 日期：结算日期
	BillDay *string `json:"BillDay,omitnil,omitempty" name:"BillDay"`
}

type BillDetail struct {
	// <p>产品名称：用户所采购的各类云产品，例如：云服务器 CVM</p>
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// <p>子产品名称：用户采购的具体产品细分类型，例如：云服务器 CVM-标准型 S1</p>
	ProductCodeName *string `json:"ProductCodeName,omitnil,omitempty" name:"ProductCodeName"`

	// <p>计费模式：资源的计费模式，区分为包年包月和按量计费</p>
	PayModeName *string `json:"PayModeName,omitnil,omitempty" name:"PayModeName"`

	// <p>项目名称：资源归属的项目，用户在控制台给资源自主分配项目，未分配则是默认项目</p>
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// <p>地域：资源所属地域，如华南地区（广州）</p>
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// <p>可用区：资源所属可用区，如广州三区</p>
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// <p>资源 ID：账单中出账对象 ID，不同产品因资源形态不同，资源内容不完全相同，如云服务器 CVM 为对应的实例 ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源别名：用户在控制台为资源设置的名称，如果未设置，则默认为空</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>交易类型，如包年包月新购、包年包月续费、按量计费扣费等类型</p>
	ActionTypeName *string `json:"ActionTypeName,omitnil,omitempty" name:"ActionTypeName"`

	// <p>订单ID：包年包月计费模式下对应子订单号。后付费计费模式下账单费用不存在订单概念，可忽略此参数。</p>
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// <p>交易ID：结算扣费单号</p>
	BillId *string `json:"BillId,omitnil,omitempty" name:"BillId"`

	// <p>扣费时间：结算扣费时间</p>
	PayTime *string `json:"PayTime,omitnil,omitempty" name:"PayTime"`

	// <p>开始使用时间：产品服务开始使用时间</p>
	FeeBeginTime *string `json:"FeeBeginTime,omitnil,omitempty" name:"FeeBeginTime"`

	// <p>结束使用时间：产品服务结束使用时间</p>
	FeeEndTime *string `json:"FeeEndTime,omitnil,omitempty" name:"FeeEndTime"`

	// <p>组件列表</p>
	ComponentSet []*BillDetailComponent `json:"ComponentSet,omitnil,omitempty" name:"ComponentSet"`

	// <p>支付者UIN：支付者的账号 ID，账号 ID 是用户在腾讯云的唯一账号标识</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// <p>使用者UIN：实际使用资源的账号 ID</p>
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// <p>操作者UIN：操作者账号 ID（预付费资源下单或后付费操作开通资源账号的 ID 或者角色 ID ）</p>
	OperateUin *string `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// <p>标签信息</p>
	Tags []*BillTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>产品编码</p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>子产品编码</p>
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// <p>交易类型编码</p>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>地域ID</p>
	RegionId *string `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>项目ID</p>
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>价格属性：该组件除单价、时长外的其他影响折扣定价的属性信息</p>
	PriceInfo []*string `json:"PriceInfo,omitnil,omitempty" name:"PriceInfo"`

	// <p>关联交易单据ID：和本笔交易关联单据 ID，如，冲销订单，记录原订单、重结订单，退费单记录对应的原购买订单号</p>
	AssociatedOrder *BillDetailAssociatedOrder `json:"AssociatedOrder,omitnil,omitempty" name:"AssociatedOrder"`

	// <p>计算说明：特殊交易类型计费结算的详细计算说明，如退费及变配</p>
	Formula *string `json:"Formula,omitnil,omitempty" name:"Formula"`

	// <p>计费规则：各产品详细的计费规则官网说明链接</p>
	FormulaUrl *string `json:"FormulaUrl,omitnil,omitempty" name:"FormulaUrl"`

	// <p>账单归属日</p>
	BillDay *string `json:"BillDay,omitnil,omitempty" name:"BillDay"`

	// <p>账单归属月</p>
	BillMonth *string `json:"BillMonth,omitnil,omitempty" name:"BillMonth"`

	// <p>账单记录ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>国内国际编码</p>
	RegionType *string `json:"RegionType,omitnil,omitempty" name:"RegionType"`

	// <p>国内国际：资源所属区域类型（国内、国际）</p>
	RegionTypeName *string `json:"RegionTypeName,omitnil,omitempty" name:"RegionTypeName"`

	// <p>备注属性（实例配置）：其他备注信息，如预留实例的预留实例类型和交易类型、CCN 产品的两端地域信息</p>
	ReserveDetail *string `json:"ReserveDetail,omitnil,omitempty" name:"ReserveDetail"`

	// <p>优惠对象</p>
	DiscountObject *string `json:"DiscountObject,omitnil,omitempty" name:"DiscountObject"`

	// <p>优惠类型</p>
	DiscountType *string `json:"DiscountType,omitnil,omitempty" name:"DiscountType"`

	// <p>优惠内容</p>
	DiscountContent *string `json:"DiscountContent,omitnil,omitempty" name:"DiscountContent"`

	// <p>资源扩展信息：体现资源维度的扩展信息，与L2账单的扩展字段信息保持一致。</p>
	ExtendField *string `json:"ExtendField,omitnil,omitempty" name:"ExtendField"`
}

type BillDetailAssociatedOrder struct {
	// 新购订单
	PrepayPurchase *string `json:"PrepayPurchase,omitnil,omitempty" name:"PrepayPurchase"`

	// 续费订单
	PrepayRenew *string `json:"PrepayRenew,omitnil,omitempty" name:"PrepayRenew"`

	// 升配订单
	PrepayModifyUp *string `json:"PrepayModifyUp,omitnil,omitempty" name:"PrepayModifyUp"`

	// 冲销订单
	ReverseOrder *string `json:"ReverseOrder,omitnil,omitempty" name:"ReverseOrder"`

	// 优惠调整后订单
	NewOrder *string `json:"NewOrder,omitnil,omitempty" name:"NewOrder"`

	// 优惠调整前订单
	Original *string `json:"Original,omitnil,omitempty" name:"Original"`
}

type BillDetailComponent struct {
	// 组件类型：用户购买的产品或服务对应的组件大类，例如：云服务器 CVM 的组件：CPU、内存等
	ComponentCodeName *string `json:"ComponentCodeName,omitnil,omitempty" name:"ComponentCodeName"`

	// 组件名称：用户购买的产品或服务，所包含的具体组件
	ItemCodeName *string `json:"ItemCodeName,omitnil,omitempty" name:"ItemCodeName"`

	// 组件刊例价：组件的官网原始单价（如果客户享受一口价/合同价则默认不展示）
	SinglePrice *string `json:"SinglePrice,omitnil,omitempty" name:"SinglePrice"`

	// 组件指定价（已废弃）
	//
	// Deprecated: SpecifiedPrice is deprecated.
	SpecifiedPrice *string `json:"SpecifiedPrice,omitnil,omitempty" name:"SpecifiedPrice"`

	// 组件价格单位：组件价格的单位，单位构成：元/用量单位/时长单位
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// 组件用量：该组件实际结算用量，组件用量 = 组件原始用量 - 抵扣用量（含资源包
	UsedAmount *string `json:"UsedAmount,omitnil,omitempty" name:"UsedAmount"`

	// 组件用量单位：组件用量对应的单位
	UsedAmountUnit *string `json:"UsedAmountUnit,omitnil,omitempty" name:"UsedAmountUnit"`

	// 原始用量/时长：组件被资源包抵扣前的原始用量/时长
	RealTotalMeasure *string `json:"RealTotalMeasure,omitnil,omitempty" name:"RealTotalMeasure"`

	// 抵扣用量/时长（含资源包）：组件被资源包抵扣的用量/时长
	DeductedMeasure *string `json:"DeductedMeasure,omitnil,omitempty" name:"DeductedMeasure"`

	// 使用时长：资源使用的时长
	TimeSpan *string `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// 时长单位：资源使用时长的单位
	TimeUnitName *string `json:"TimeUnitName,omitnil,omitempty" name:"TimeUnitName"`

	// 组件原价：原价 = 组件刊例价 * 组件用量 * 使用时长（如果客户享受一口价/合同价则默认不展示，退费类场景也默认不展示）
	Cost *string `json:"Cost,omitnil,omitempty" name:"Cost"`

	// 折扣率：本资源享受的折扣率（如果客户享受一口价/合同价则默认不展示，退费场景也默认不展示）
	Discount *string `json:"Discount,omitnil,omitempty" name:"Discount"`

	// 优惠类型
	ReduceType *string `json:"ReduceType,omitnil,omitempty" name:"ReduceType"`

	// 优惠后总价：优惠后总价=（原价 - 预留实例抵扣原价 - 节省计划抵扣原价）* 折扣率
	RealCost *string `json:"RealCost,omitnil,omitempty" name:"RealCost"`

	// 优惠券支出：使用各类优惠券（如代金券、现金券等）支付的金额
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// 现金账户支出：通过现金账户支付的金额
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// 赠送账户支出：使用赠送金支付的金额
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// 分成金账户支出：通过分成金账户支付的金额
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// 组件类型编码
	ItemCode *string `json:"ItemCode,omitnil,omitempty" name:"ItemCode"`

	// 组件名称编码
	ComponentCode *string `json:"ComponentCode,omitnil,omitempty" name:"ComponentCode"`

	// 组件单价：组件的折后单价，组件单价 = 刊例价 * 折扣
	ContractPrice *string `json:"ContractPrice,omitnil,omitempty" name:"ContractPrice"`

	// 实例类型：购买的产品服务对应的实例类型，包括资源包、RI、SP、竞价实例。正常的实例展示默认为不展示
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 预留实例抵扣的使用时长：本产品或服务使用预留实例抵扣的使用时长
	RiTimeSpan *string `json:"RiTimeSpan,omitnil,omitempty" name:"RiTimeSpan"`

	// 预留实例抵扣组件原价：本产品或服务使用预留实例抵扣的组件原价金额
	OriginalCostWithRI *string `json:"OriginalCostWithRI,omitnil,omitempty" name:"OriginalCostWithRI"`

	// 节省计划抵扣率：节省计划可用余额额度范围内，节省计划对于此组件打的折扣率
	SPDeductionRate *string `json:"SPDeductionRate,omitnil,omitempty" name:"SPDeductionRate"`

	// 节省计划抵扣金额（已废弃）
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: SPDeduction is deprecated.
	SPDeduction *string `json:"SPDeduction,omitnil,omitempty" name:"SPDeduction"`

	// 节省计划抵扣组件原价：节省计划抵扣原价=节省计划包抵扣金额/节省计划抵扣率
	OriginalCostWithSP *string `json:"OriginalCostWithSP,omitnil,omitempty" name:"OriginalCostWithSP"`

	// 混合折扣率：综合各类折扣抵扣信息后的最终折扣率，混合折扣率 = 优惠后总价 / 组件原价
	BlendedDiscount *string `json:"BlendedDiscount,omitnil,omitempty" name:"BlendedDiscount"`

	// 配置描述：资源配置规格信息
	ComponentConfig []*BillDetailComponentConfig `json:"ComponentConfig,omitnil,omitempty" name:"ComponentConfig"`
}

type BillDetailComponentConfig struct {
	// 配置描述名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 配置描述值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type BillDistributionResourceSummary struct {
	// 产品名称：用户所采购的各类云产品，例如：云服务器 CVM
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// 子产品名称：用户采购的具体产品细分类型，例如：云服务器 CVM-标准型 S1
	ProductCodeName *string `json:"ProductCodeName,omitnil,omitempty" name:"ProductCodeName"`

	// 计费模式：资源的计费模式，区分为包年包月和按量计费
	PayModeName *string `json:"PayModeName,omitnil,omitempty" name:"PayModeName"`

	// 项目名称：资源归属的项目，用户在控制台给资源自主分配项目，未分配则是默认项目
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// 地域：资源所属地域，如华南地区（广州）
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// 可用区：资源所属可用区，如广州三区
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// 资源 ID：账单中出账对象 ID，不同产品因资源形态不同，资源内容不完全相同，如云服务器 CVM 为对应的实例 ID	
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 资源别名：用户在控制台为资源设置的名称，如果未设置，则默认为空
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// 交易类型：如包年包月新购、包年包月续费、按量计费扣费等类型
	ActionTypeName *string `json:"ActionTypeName,omitnil,omitempty" name:"ActionTypeName"`

	// 订单ID：包年包月计费模式下订购的订单号
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// 扣费时间：结算扣费时间
	PayTime *string `json:"PayTime,omitnil,omitempty" name:"PayTime"`

	// 开始使用时间：产品服务开始使用时间
	FeeBeginTime *string `json:"FeeBeginTime,omitnil,omitempty" name:"FeeBeginTime"`

	// 结束使用时间：产品服务结束使用时间
	FeeEndTime *string `json:"FeeEndTime,omitnil,omitempty" name:"FeeEndTime"`

	// 配置描述：该资源下的计费项名称和用量合并展示，仅在资源账单体现
	ConfigDesc *string `json:"ConfigDesc,omitnil,omitempty" name:"ConfigDesc"`

	// 扩展字段1：产品对应的扩展属性信息，仅在资源账单体现
	ExtendField1 *string `json:"ExtendField1,omitnil,omitempty" name:"ExtendField1"`

	// 扩展字段2：产品对应的扩展属性信息，仅在资源账单体现
	ExtendField2 *string `json:"ExtendField2,omitnil,omitempty" name:"ExtendField2"`

	// 原价：原价 = 组件刊例价 * 组件用量 * 使用时长（如果客户享受一口价/合同价则默认不展示，退费类场景也默认不展示）
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`

	// 折扣率：本资源享受的折扣率（如果客户享受一口价/合同价则默认不展示，退费场景也默认不展示）
	Discount *string `json:"Discount,omitnil,omitempty" name:"Discount"`

	// 优惠类型
	ReduceType *string `json:"ReduceType,omitnil,omitempty" name:"ReduceType"`

	// 优惠后总价
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 优惠券支出：使用各类优惠券（如代金券、现金券等）支付的金额
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// 现金账户支出：通过现金账户支付的金额
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// 赠送账户支出：使用赠送金支付的金额
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// 分成金账户支出：通过分成金账户支付的金额
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// 扩展字段3：产品对应的扩展属性信息，仅在资源账单体现
	ExtendField3 *string `json:"ExtendField3,omitnil,omitempty" name:"ExtendField3"`

	// 扩展字段4：产品对应的扩展属性信息，仅在资源账单体现
	ExtendField4 *string `json:"ExtendField4,omitnil,omitempty" name:"ExtendField4"`

	// 扩展字段5：产品对应的扩展属性信息，仅在资源账单体现
	ExtendField5 *string `json:"ExtendField5,omitnil,omitempty" name:"ExtendField5"`

	// 标签信息
	Tags []*BillTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 使用者UIN：实际使用资源的账号 ID
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// 操作者UIN：操作者账号 ID（预付费资源下单或后付费操作开通资源账号的 ID 或者角色 ID ）
	OperateUin *string `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// 产品编码
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// 子产品编码
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 地域ID
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// 实例类型：购买的产品服务对应的实例类型，包括资源包、RI、SP、竞价实例。正常的实例展示默认为不展示
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 预留实例抵扣组件原价：本产品或服务使用预留实例抵扣的组件原价金额	
	OriginalCostWithRI *string `json:"OriginalCostWithRI,omitnil,omitempty" name:"OriginalCostWithRI"`

	// 节省计划抵扣金额（已废弃）
	//
	// Deprecated: SPDeduction is deprecated.
	SPDeduction *string `json:"SPDeduction,omitnil,omitempty" name:"SPDeduction"`

	// 节省计划抵扣组件原价：节省计划抵扣原价=节省计划包抵扣金额/节省计划抵扣率	
	OriginalCostWithSP *string `json:"OriginalCostWithSP,omitnil,omitempty" name:"OriginalCostWithSP"`

	// 账单归属月
	BillMonth *string `json:"BillMonth,omitnil,omitempty" name:"BillMonth"`
}

type BillInstanceType struct {
	// 实例类型编码
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 实例类型：购买的产品服务对应的实例类型，包括资源包、RI、SP、竞价实例。常规实例默认展示“-”
	InstanceTypeName *string `json:"InstanceTypeName,omitnil,omitempty" name:"InstanceTypeName"`
}

type BillItem struct {
	// 组件名称编码
	ItemCode *string `json:"ItemCode,omitnil,omitempty" name:"ItemCode"`

	// 组件名称：用户购买的产品或服务，所包含的具体组件
	ItemCodeName *string `json:"ItemCodeName,omitnil,omitempty" name:"ItemCodeName"`
}

type BillOperateUin struct {
	// 操作者 UIN：操作者账号 ID（预付费资源下单或后付费操作开通资源账号的ID或者角色 ID）
	OperateUin *string `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`
}

type BillOwnerUin struct {
	// 使用者 UIN：实际使用资源的账号 ID
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`
}

type BillPayMode struct {
	// 计费模式编码
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 计费模式：资源的计费模式，区分为包年包月和按量计费
	PayModeName *string `json:"PayModeName,omitnil,omitempty" name:"PayModeName"`
}

type BillProduct struct {
	// 子产品编码
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 子产品名称：用户采购的具体产品细分类型
	ProductCodeName *string `json:"ProductCodeName,omitnil,omitempty" name:"ProductCodeName"`
}

type BillProductLink struct {
	// 子产品编码
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 子产品名称
	ProductCodeName *string `json:"ProductCodeName,omitnil,omitempty" name:"ProductCodeName"`

	// 组件名称
	Children []*BillItem `json:"Children,omitnil,omitempty" name:"Children"`
}

type BillProject struct {
	// 项目ID
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 项目名称：资源归属的项目，用户在控制台给资源自主分配项目，未分配则是默认项目
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`
}

type BillRegion struct {
	// 地域ID
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// 地域名称：资源所属地域
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`
}

type BillResourceSummary struct {
	// 产品名称：用户所采购的各类云产品，例如：云服务器 CVM
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// 子产品名称：用户采购的具体产品细分类型，例如：云服务器 CVM-标准型 S1
	ProductCodeName *string `json:"ProductCodeName,omitnil,omitempty" name:"ProductCodeName"`

	// 计费模式：资源的计费模式，区分为包年包月和按量计费
	PayModeName *string `json:"PayModeName,omitnil,omitempty" name:"PayModeName"`

	// 项目名称：资源归属的项目，用户在控制台给资源自主分配项目，未分配则是默认项目
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// 地域：资源所属地域，如华南地区（广州）
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// 可用区：资源所属可用区，如广州三区
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// 资源 ID：账单中出账对象 ID，不同产品因资源形态不同，资源内容不完全相同，如云服务器 CVM 为对应的实例 ID	
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 资源别名：用户在控制台为资源设置的名称，如果未设置，则默认为空
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// 交易类型：如包年包月新购、包年包月续费、按量计费扣费等类型
	ActionTypeName *string `json:"ActionTypeName,omitnil,omitempty" name:"ActionTypeName"`

	// 订单ID：包年包月计费模式下订购的订单号
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// 扣费时间：结算扣费时间
	PayTime *string `json:"PayTime,omitnil,omitempty" name:"PayTime"`

	// 开始使用时间：产品服务开始使用时间
	FeeBeginTime *string `json:"FeeBeginTime,omitnil,omitempty" name:"FeeBeginTime"`

	// 结束使用时间：产品服务结束使用时间
	FeeEndTime *string `json:"FeeEndTime,omitnil,omitempty" name:"FeeEndTime"`

	// 配置描述：该资源下的计费项名称和用量合并展示，仅在资源账单体现
	ConfigDesc *string `json:"ConfigDesc,omitnil,omitempty" name:"ConfigDesc"`

	// 扩展字段1：产品对应的扩展属性信息，仅在资源账单体现
	ExtendField1 *string `json:"ExtendField1,omitnil,omitempty" name:"ExtendField1"`

	// 扩展字段2：产品对应的扩展属性信息，仅在资源账单体现
	ExtendField2 *string `json:"ExtendField2,omitnil,omitempty" name:"ExtendField2"`

	// 原价：原价 = 组件刊例价 * 组件用量 * 使用时长（如果客户享受一口价/合同价则默认不展示，退费类场景也默认不展示）
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`

	// 折扣率：本资源享受的折扣率（如果客户享受一口价/合同价则默认不展示，退费场景也默认不展示）
	Discount *string `json:"Discount,omitnil,omitempty" name:"Discount"`

	// 优惠类型
	ReduceType *string `json:"ReduceType,omitnil,omitempty" name:"ReduceType"`

	// 优惠后总价
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 优惠券支出：使用各类优惠券（如代金券、现金券等）支付的金额
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// 现金账户支出：通过现金账户支付的金额
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// 赠送账户支出：使用赠送金支付的金额
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// 分成金账户支出：通过分成金账户支付的金额
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// 扩展字段3：产品对应的扩展属性信息，仅在资源账单体现
	ExtendField3 *string `json:"ExtendField3,omitnil,omitempty" name:"ExtendField3"`

	// 扩展字段4：产品对应的扩展属性信息，仅在资源账单体现
	ExtendField4 *string `json:"ExtendField4,omitnil,omitempty" name:"ExtendField4"`

	// 扩展字段5：产品对应的扩展属性信息，仅在资源账单体现
	ExtendField5 *string `json:"ExtendField5,omitnil,omitempty" name:"ExtendField5"`

	// 标签信息
	Tags []*BillTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 支付者UIN：支付者的账号 ID，账号 ID 是用户在腾讯云的唯一账号标识
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// 使用者UIN：实际使用资源的账号 ID
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// 操作者UIN：操作者账号 ID（预付费资源下单或后付费操作开通资源账号的 ID 或者角色 ID ）
	OperateUin *string `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// 产品编码
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// 子产品编码
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 地域ID
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// 实例类型：购买的产品服务对应的实例类型，包括资源包、RI、SP、竞价实例。正常的实例展示默认为不展示
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// 预留实例抵扣组件原价：本产品或服务使用预留实例抵扣的组件原价金额	
	OriginalCostWithRI *string `json:"OriginalCostWithRI,omitnil,omitempty" name:"OriginalCostWithRI"`

	// 节省计划抵扣金额（已废弃）
	//
	// Deprecated: SPDeduction is deprecated.
	SPDeduction *string `json:"SPDeduction,omitnil,omitempty" name:"SPDeduction"`

	// 节省计划抵扣组件原价：节省计划抵扣原价=节省计划包抵扣金额/节省计划抵扣率	
	OriginalCostWithSP *string `json:"OriginalCostWithSP,omitnil,omitempty" name:"OriginalCostWithSP"`

	// 账单归属月
	BillMonth *string `json:"BillMonth,omitnil,omitempty" name:"BillMonth"`
}

type BillTag struct {
	// 标签键
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 标签值
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type BillTagInfo struct {
	// 分账标签键
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 标签值
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type BillTransactionInfo struct {
	// 收支类型：deduct 扣费, recharge 充值, return 退费， block 冻结, unblock 解冻
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 流水金额，单位（分）；正数表示入账，负数表示出账
	Amount *int64 `json:"Amount,omitnil,omitempty" name:"Amount"`

	// 可用余额，单位（分）；正数表示入账，负数表示出账
	Balance *int64 `json:"Balance,omitnil,omitempty" name:"Balance"`

	// 流水号，如20190131020000236005203583326401
	BillId *string `json:"BillId,omitnil,omitempty" name:"BillId"`

	// 描述信息
	OperationInfo *string `json:"OperationInfo,omitnil,omitempty" name:"OperationInfo"`

	// 操作时间"2019-01-31 23:35:10.000"
	OperationTime *string `json:"OperationTime,omitnil,omitempty" name:"OperationTime"`

	// 现金账户余额，单位（分）
	Cash *int64 `json:"Cash,omitnil,omitempty" name:"Cash"`

	// 赠送金余额，单位（分）
	Incentive *int64 `json:"Incentive,omitnil,omitempty" name:"Incentive"`

	// 冻结余额，单位（分）
	Freezing *int64 `json:"Freezing,omitnil,omitempty" name:"Freezing"`

	// 交易渠道
	PayChannel *string `json:"PayChannel,omitnil,omitempty" name:"PayChannel"`

	// 扣费模式：trade 包年包月(预付费)，hourh  按量-小时结，hourd 按量-日结，hourm 按量-月结，month 按量-月结
	DeductMode *string `json:"DeductMode,omitnil,omitempty" name:"DeductMode"`
}

type BillZoneId struct {
	// 可用区ID
	ZoneId *int64 `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// 可用区：资源所属可用区
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`
}

type BudgetConditionsForm struct {
	// <p>产品</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Business []*string `json:"Business,omitnil,omitempty" name:"Business"`

	// <p>计费模式</p><p>枚举值：</p><ul><li>prePay： 包年包月</li><li>postPay： 按量计费</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PayMode []*string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>子产品</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProductCodes []*string `json:"ProductCodes,omitnil,omitempty" name:"ProductCodes"`

	// <p>组件编码</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ComponentCodes []*string `json:"ComponentCodes,omitnil,omitempty" name:"ComponentCodes"`

	// <p>地域</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ZoneIds []*string `json:"ZoneIds,omitnil,omitempty" name:"ZoneIds"`

	// <p>可用区</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RegionIds []*string `json:"RegionIds,omitnil,omitempty" name:"RegionIds"`

	// <p>项目</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>交易类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ActionTypes []*string `json:"ActionTypes,omitnil,omitempty" name:"ActionTypes"`

	// <p>消耗类型</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConsumptionTypes []*string `json:"ConsumptionTypes,omitnil,omitempty" name:"ConsumptionTypes"`

	// <p>标签</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*TagsForm `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>末级分账单元</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	PayerUins []*string `json:"PayerUins,omitnil,omitempty" name:"PayerUins"`

	// <p>主用户Uin</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OwnerUins []*string `json:"OwnerUins,omitnil,omitempty" name:"OwnerUins"`

	// <p>末级分账单元唯一键</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TreeNodeUniqKeys []*string `json:"TreeNodeUniqKeys,omitnil,omitempty" name:"TreeNodeUniqKeys"`
}

type BudgetExtend struct {
	// 预算名称
	BudgetName *string `json:"BudgetName,omitnil,omitempty" name:"BudgetName"`

	// <p>预算额度，单位：元</p>
	BudgetQuota *string `json:"BudgetQuota,omitnil,omitempty" name:"BudgetQuota"`

	// DAY 天，MONTH 月度，QUARTER 季度 ，YEAR 年度
	CycleType *string `json:"CycleType,omitnil,omitempty" name:"CycleType"`

	// BILL  系统账单，CONSUMPTION  消耗账单
	BillType *string `json:"BillType,omitnil,omitempty" name:"BillType"`

	// COST 原价，REAL_COST 实际费用，CASH 现金，INCENTIVE 赠送金，VOUCHER 代金券，TRANSFER 分成金，TAX 税，AMOUNT_BEFORE_TAX 现金支付(税前)
	FeeType *string `json:"FeeType,omitnil,omitempty" name:"FeeType"`

	// <p>有效期起始时间</p><p>周期为天时格式为 2025-01-01；周期为月时格式为 2025-01</p>
	PeriodBegin *string `json:"PeriodBegin,omitnil,omitempty" name:"PeriodBegin"`

	// <p>有效期结束时间</p><p>周期为天时格式为 2025-12-01；周期为月时格式为 2025-12</p>
	PeriodEnd *string `json:"PeriodEnd,omitnil,omitempty" name:"PeriodEnd"`

	// COST，USAGE，RI，SP
	Dimensions *string `json:"Dimensions,omitnil,omitempty" name:"Dimensions"`

	// FIX 固定值，CYCLE 不同值
	PlanType *string `json:"PlanType,omitnil,omitempty" name:"PlanType"`

	// 阈值提醒
	WarnJson []*BudgetWarn `json:"WarnJson,omitnil,omitempty" name:"WarnJson"`

	// 用户Uin
	PayerUin *uint64 `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// 波动提醒
	WaveThresholdJson []*WaveThresholdForm `json:"WaveThresholdJson,omitnil,omitempty" name:"WaveThresholdJson"`

	// 预算备注
	BudgetNote *string `json:"BudgetNote,omitnil,omitempty" name:"BudgetNote"`

	// 自定义发送对象信息
	SendDetail *string `json:"SendDetail,omitnil,omitempty" name:"SendDetail"`

	// 0:默认uin发送
	DefaultMode *int64 `json:"DefaultMode,omitnil,omitempty" name:"DefaultMode"`

	// CUS 自定义预算，ZERO_COST 零支出预算模板，BY_MONTH 按月费用预算模板
	// 注意：此字段可能返回 null，表示取不到有效值。
	TemplateType *string `json:"TemplateType,omitnil,omitempty" name:"TemplateType"`

	// (1, "未超支"),
	// (2, "超支")
	MoneyStatus *int64 `json:"MoneyStatus,omitnil,omitempty" name:"MoneyStatus"`

	// 提醒次数
	RemindTimes *int64 `json:"RemindTimes,omitnil,omitempty" name:"RemindTimes"`

	// 创建预算时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新预算时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 预算关联Id
	BudgetId *string `json:"BudgetId,omitnil,omitempty" name:"BudgetId"`

	// NO_FORECAST(没有设置预测),
	//  FORECAST_NO_DATA(设置了预测,但是没有数据),
	// FORECAST_HAS_DATA(设置了预测,且有预测数据)
	// 注意：此字段可能返回 null，表示取不到有效值。
	HasForecast *string `json:"HasForecast,omitnil,omitempty" name:"HasForecast"`

	// <p>预测费用，单位：元</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ForecastCost *string `json:"ForecastCost,omitnil,omitempty" name:"ForecastCost"`

	// 预测进度
	// 注意：此字段可能返回 null，表示取不到有效值。
	ForecastProgress *string `json:"ForecastProgress,omitnil,omitempty" name:"ForecastProgress"`

	// <p>实际费用，单位：元</p>
	RealCost *string `json:"RealCost,omitnil,omitempty" name:"RealCost"`

	// 自定义发送
	BudgetSendInfoForm []*BudgetSendInfoDto `json:"BudgetSendInfoForm,omitnil,omitempty" name:"BudgetSendInfoForm"`

	// 当前周期
	CurDateDesc *string `json:"CurDateDesc,omitnil,omitempty" name:"CurDateDesc"`

	//  EXPIRED  已过期
	// ACTIVE 生效中
	// UNACTIVATED 已失效
	// ACTIVATED 待生效
	BudgetStatus *string `json:"BudgetStatus,omitnil,omitempty" name:"BudgetStatus"`

	// 预算维度范围条件
	// 注意：此字段可能返回 null，表示取不到有效值。
	DimensionsRange *BudgetConditionsForm `json:"DimensionsRange,omitnil,omitempty" name:"DimensionsRange"`

	// 预算进度
	// 注意：此字段可能返回 null，表示取不到有效值。
	BudgetProgress *string `json:"BudgetProgress,omitnil,omitempty" name:"BudgetProgress"`

	// 预算类型设置为计划预算时返回预算额度
	// 注意：此字段可能返回 null，表示取不到有效值。
	BudgetQuotaJson []*BudgetPlan `json:"BudgetQuotaJson,omitnil,omitempty" name:"BudgetQuotaJson"`
}

type BudgetInfoApiResponse struct {
	// 预算项目id
	BudgetId *string `json:"BudgetId,omitnil,omitempty" name:"BudgetId"`

	// 更新预算时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type BudgetInfoDiffEntity struct {
	// 变更属性
	Property *string `json:"Property,omitnil,omitempty" name:"Property"`

	// 变更前内容
	// 注意：此字段可能返回 null，表示取不到有效值。
	Before *string `json:"Before,omitnil,omitempty" name:"Before"`

	// 变更后内容
	// 注意：此字段可能返回 null，表示取不到有效值。
	After *string `json:"After,omitnil,omitempty" name:"After"`
}

type BudgetOperationLogEntity struct {
	// 支付者Uin
	PayerUin *uint64 `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// 使用者Uin
	OwnerUin *uint64 `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// 操作用户Uin
	OperateUin *uint64 `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// 日期
	BillDay *uint64 `json:"BillDay,omitnil,omitempty" name:"BillDay"`

	// 月份
	BillMonth *string `json:"BillMonth,omitnil,omitempty" name:"BillMonth"`

	// 修改类型：ADD(新增)、UPDATE(更新)、DELETE(删除)
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// 变更信息
	DiffValue []*BudgetInfoDiffEntity `json:"DiffValue,omitnil,omitempty" name:"DiffValue"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// 修改渠道：CONSOLE/API
	OperationChannel *string `json:"OperationChannel,omitnil,omitempty" name:"OperationChannel"`

	// 预算项目id
	BudgetId *string `json:"BudgetId,omitnil,omitempty" name:"BudgetId"`
}

type BudgetPlan struct {
	// 前端页面日期显示
	// 注意：此字段可能返回 null，表示取不到有效值。
	DateDesc *string `json:"DateDesc,omitnil,omitempty" name:"DateDesc"`

	// 预算额度
	// 注意：此字段可能返回 null，表示取不到有效值。
	Quota *string `json:"Quota,omitnil,omitempty" name:"Quota"`
}

type BudgetRemindRecordList struct {
	// 自动优化 COUNT SQL 如果遇到 jSqlParser 无法解析情况，设置该参数为 false
	// 注意：此字段可能返回 null，表示取不到有效值。
	OptimizeCountSql *bool `json:"OptimizeCountSql,omitnil,omitempty" name:"OptimizeCountSql"`

	// 分页
	// 注意：此字段可能返回 null，表示取不到有效值。
	Pages *uint64 `json:"Pages,omitnil,omitempty" name:"Pages"`

	// 排序字段信息，允许前端传入的时候，注意 SQL 注入问题，可以使用 SqlInjectionUtils.check(...) 检查文本
	// 注意：此字段可能返回 null，表示取不到有效值。
	Orders []*OrderDto `json:"Orders,omitnil,omitempty" name:"Orders"`

	// <p>分页查询计数标识</p><p>用于预算提醒历史列表分页统计总记录数，由分页组件自动生成，业务侧无需传入</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CountId *string `json:"CountId,omitnil,omitempty" name:"CountId"`

	// 分页大小
	// 注意：此字段可能返回 null，表示取不到有效值。
	Size *uint64 `json:"Size,omitnil,omitempty" name:"Size"`

	// 总量
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 单页分页条数限制
	// 注意：此字段可能返回 null，表示取不到有效值。
	MaxLimit *string `json:"MaxLimit,omitnil,omitempty" name:"MaxLimit"`

	// 查询数据列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Records []*BudgetRemindRecords `json:"Records,omitnil,omitempty" name:"Records"`

	// 当前页
	// 注意：此字段可能返回 null，表示取不到有效值。
	Current *uint64 `json:"Current,omitnil,omitempty" name:"Current"`

	// 是否进行 count 查询，如果只想查询到列表不要查询总记录数，设置该参数为 false
	// 注意：此字段可能返回 null，表示取不到有效值。
	SearchCount *bool `json:"SearchCount,omitnil,omitempty" name:"SearchCount"`
}

type BudgetRemindRecords struct {
	// 预算周期
	DateDesc *string `json:"DateDesc,omitnil,omitempty" name:"DateDesc"`

	// 实际费用
	RealCost *string `json:"RealCost,omitnil,omitempty" name:"RealCost"`

	// 预算值额度
	BudgetQuota *string `json:"BudgetQuota,omitnil,omitempty" name:"BudgetQuota"`

	// 提醒类型。
	// 枚举值:
	// BUDGET 预算提醒,
	// WAVE 波动提醒.
	// 注意：此字段可能返回 null，表示取不到有效值。
	AlarmType *string `json:"AlarmType,omitnil,omitempty" name:"AlarmType"`

	// 消息内容
	// 注意：此字段可能返回 null，表示取不到有效值。
	MessageContent *string `json:"MessageContent,omitnil,omitempty" name:"MessageContent"`

	// 发送时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	SendTime *int64 `json:"SendTime,omitnil,omitempty" name:"SendTime"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *int64 `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`
}

type BudgetSendInfoDto struct {
	// <p>通知周期，使用数字表示星期几（1-7），多个用逗号隔开</p><p>枚举值：</p><ul><li>1： 周一</li><li>2： 周二</li><li>3： 周三</li><li>4： 周四</li><li>5： 周五</li><li>6： 周六</li><li>7： 周日</li></ul>
	// 注意：此字段可能返回 null，表示取不到有效值。
	WeekDays []*uint64 `json:"WeekDays,omitnil,omitempty" name:"WeekDays"`

	// 接收类型。
	// 枚举值:
	// UIN 默认模式,
	// USER 用户,
	// GROUP 用户组。
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReceiverType *string `json:"ReceiverType,omitnil,omitempty" name:"ReceiverType"`

	// 发送接收窗口HH:mm:ss
	// 注意：此字段可能返回 null，表示取不到有效值。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 预算配置id（预算名称）
	// 注意：此字段可能返回 null，表示取不到有效值。
	BudgetId *int64 `json:"BudgetId,omitnil,omitempty" name:"BudgetId"`

	// 接收渠道,逗号隔开;
	// 枚举值:
	// TITLE 标题，
	// SITE 站内信,
	// EMAIL 邮件,
	// SMS 短信,
	// WECHAT 微信,
	// VOICE 语音,
	// QYWX 企业微信;
	// 注意：此字段可能返回 null，表示取不到有效值。
	NoticeWays []*string `json:"NoticeWays,omitnil,omitempty" name:"NoticeWays"`

	// 发送开始窗口HH:mm:ss
	// 注意：此字段可能返回 null，表示取不到有效值。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>预算提醒配置记录 ID（唯一标识）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 用户id,用户组id
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReceiverIds []*uint64 `json:"ReceiverIds,omitnil,omitempty" name:"ReceiverIds"`
}

type BudgetWarn struct {
	// ACTUAL 实际金额，
	// FORECAST 预测金额
	WarnType *string `json:"WarnType,omitnil,omitempty" name:"WarnType"`

	// PERCENTAGE 预算金额的百分比，ABS 固定值
	CalType *string `json:"CalType,omitnil,omitempty" name:"CalType"`

	// <p>阈值（大于等于0），CalType 为 PERCENTAGE 时为百分比，CalType 为 ABS 时单位为元</p>
	ThresholdValue *string `json:"ThresholdValue,omitnil,omitempty" name:"ThresholdValue"`
}

type BusinessSummaryInfo struct {
	// 产品编码
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// 产品名称：用户所采购的各类云产品，例如：云服务器 CVM
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// 原价，单位为元。TotalCost字段自账单3.0（即2021-05）之后开始生效，账单3.0之前返回"-"。合同价的情况下，TotalCost字段与官网价格存在差异，也返回“-”。
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`

	// 优惠后总价
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 现金账户支出：通过现金账户支付的金额
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// 赠送账户支出：使用赠送金支付的金额
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// 优惠券支出：使用各类优惠券（如代金券、现金券等）支付的金额
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// 分成金账户支出：通过分成金账户支付的金额
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`
}

type BusinessSummaryOverviewItem struct {
	// 产品编码
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// 产品名称：用户所采购的各类云产品，例如：云服务器 CVM
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// 费用所占百分比，两位小数
	RealTotalCostRatio *string `json:"RealTotalCostRatio,omitnil,omitempty" name:"RealTotalCostRatio"`

	// 优惠后总价
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 现金账户支出：通过现金账户支付的金额
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// 赠送账户支出：使用赠送金支付的金额
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// 优惠券支出：使用各类优惠券（如代金券、现金券等）支付的金额
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// 分成金账户支出：通过分成金账户支付的金额
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// 账单月份，格式2019-08
	BillMonth *string `json:"BillMonth,omitnil,omitempty" name:"BillMonth"`

	// 原价，单位为元。TotalCost字段自账单3.0（即2021-05）之后开始生效，账单3.0之前返回"-"。合同价的情况下，TotalCost字段与官网价格存在差异，也返回“-”。
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`
}

type BusinessSummaryTotal struct {
	// 优惠后总价
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 优惠券支出：使用各类优惠券（如代金券、现金券等）支付的金额
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// 赠送账户支出：使用赠送金支付的金额
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// 现金账户支出：通过现金账户支付的金额
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// 分成金账户支出：通过分成金账户支付的金额
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// 原价，单位为元。TotalCost字段自账单3.0（即2021-05）之后开始生效，账单3.0之前返回"-"。合同价的情况下，TotalCost字段与官网价格存在差异，也返回“-”。
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`
}

type ConditionBusiness struct {
	// 产品名称代码
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// 产品名称
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`
}

type ConditionPayMode struct {
	// 付费模式
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 付费模式名称
	PayModeName *string `json:"PayModeName,omitnil,omitempty" name:"PayModeName"`
}

type ConditionProject struct {
	// 项目ID
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 项目名称
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`
}

type ConditionRegion struct {
	// 地域ID
	RegionId *string `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// 地域名称
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`
}

type Conditions struct {
	// <p>只支持6个月和12个月两个值</p>
	TimeRange *uint64 `json:"TimeRange,omitnil,omitempty" name:"TimeRange"`

	// <p>产品名称代码</p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>项目ID</p>
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>地域ID</p>
	RegionId *int64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>付费模式，可选prePay和postPay</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>资源关键字</p>
	ResourceKeyword *string `json:"ResourceKeyword,omitnil,omitempty" name:"ResourceKeyword"`

	// <p>产品名称代码</p>
	BusinessCodes []*string `json:"BusinessCodes,omitnil,omitempty" name:"BusinessCodes"`

	// <p>子产品名称代码</p>
	ProductCodes []*string `json:"ProductCodes,omitnil,omitempty" name:"ProductCodes"`

	// <p>地域ID</p>
	RegionIds []*int64 `json:"RegionIds,omitnil,omitempty" name:"RegionIds"`

	// <p>项目ID</p>
	ProjectIds []*int64 `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>付费模式，可选prePay和postPay</p>
	PayModes []*string `json:"PayModes,omitnil,omitempty" name:"PayModes"`

	// <p>交易类型</p>
	ActionTypes []*string `json:"ActionTypes,omitnil,omitempty" name:"ActionTypes"`

	// <p>是否隐藏0元流水</p>
	HideFreeCost *int64 `json:"HideFreeCost,omitnil,omitempty" name:"HideFreeCost"`

	// <p>排序规则，可选desc和asc</p>
	OrderByCost *string `json:"OrderByCost,omitnil,omitempty" name:"OrderByCost"`

	// <p>交易ID</p>
	BillIds []*string `json:"BillIds,omitnil,omitempty" name:"BillIds"`

	// <p>组件编码</p>
	ComponentCodes []*string `json:"ComponentCodes,omitnil,omitempty" name:"ComponentCodes"`

	// <p>文件ID</p>
	FileIds []*string `json:"FileIds,omitnil,omitempty" name:"FileIds"`

	// <p>文件类型</p>
	FileTypes []*string `json:"FileTypes,omitnil,omitempty" name:"FileTypes"`

	// <p>状态</p>
	Status []*uint64 `json:"Status,omitnil,omitempty" name:"Status"`
}

type ConsumptionBusinessSummaryDataItem struct {
	// <p>产品名称代码</p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>产品名称</p>
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// <p>折后总价</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// <p>费用趋势</p>
	Trend *ConsumptionSummaryTrend `json:"Trend,omitnil,omitempty" name:"Trend"`

	// <p>现金</p>
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// <p>赠送金</p>
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// <p>代金券</p>
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// <p>分成金</p>
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// <p>地域名称（仅在地域汇总中展示）</p>
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// <p>待分摊金额</p><p>剩余待分摊的折后总金额</p>
	LeftRealTotalCost *string `json:"LeftRealTotalCost,omitnil,omitempty" name:"LeftRealTotalCost"`
}

type ConsumptionProjectSummaryDataItem struct {
	// <p>项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>项目名称</p>
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// <p>折后总价</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// <p>趋势</p>
	Trend *ConsumptionSummaryTrend `json:"Trend,omitnil,omitempty" name:"Trend"`

	// <p>产品消耗详情</p>
	Business []*ConsumptionBusinessSummaryDataItem `json:"Business,omitnil,omitempty" name:"Business"`

	// <p>现金</p>
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// <p>赠送金</p>
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// <p>代金券</p>
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// <p>分成金</p>
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// <p>待分摊金额</p><p>剩余待分摊的折后总金额</p>
	LeftRealTotalCost *string `json:"LeftRealTotalCost,omitnil,omitempty" name:"LeftRealTotalCost"`
}

type ConsumptionRegionSummaryDataItem struct {
	// <p>地域ID</p>
	RegionId *string `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>地域名称</p>
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// <p>折后总价，单位：元</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// <p>趋势</p>
	Trend *ConsumptionSummaryTrend `json:"Trend,omitnil,omitempty" name:"Trend"`

	// <p>产品消费详情</p>
	Business []*ConsumptionBusinessSummaryDataItem `json:"Business,omitnil,omitempty" name:"Business"`

	// <p>现金，单位：元</p>
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// <p>代金券，单位：元</p>
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// <p>赠送金，单位：元</p>
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// <p>分成金，单位：元</p>
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// <p>待分摊金额，单位：元</p><p>剩余待分摊的折后总金额</p>
	LeftRealTotalCost *string `json:"LeftRealTotalCost,omitnil,omitempty" name:"LeftRealTotalCost"`
}

type ConsumptionResourceSummaryConditionValue struct {
	// 产品列表
	Business []*ConditionBusiness `json:"Business,omitnil,omitempty" name:"Business"`

	// 项目列表
	Project []*ConditionProject `json:"Project,omitnil,omitempty" name:"Project"`

	// 地域列表
	Region []*ConditionRegion `json:"Region,omitnil,omitempty" name:"Region"`

	// 付费模式列表
	PayMode []*ConditionPayMode `json:"PayMode,omitnil,omitempty" name:"PayMode"`
}

type ConsumptionResourceSummaryDataItem struct {
	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源名称</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>折后总价，单位：元</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// <p>现金花费，单位：元</p>
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// <p>项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>项目名称</p>
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// <p>地域ID</p>
	RegionId *string `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>地域名称</p>
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// <p>付费模式</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>付费模式名称</p>
	PayModeName *string `json:"PayModeName,omitnil,omitempty" name:"PayModeName"`

	// <p>产品名称代码</p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>产品名称</p>
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// <p>消耗类型</p>
	ConsumptionTypeName *string `json:"ConsumptionTypeName,omitnil,omitempty" name:"ConsumptionTypeName"`

	// <p>折前价，单位：元</p>
	RealCost *string `json:"RealCost,omitnil,omitempty" name:"RealCost"`

	// <p>费用起始时间</p>
	FeeBeginTime *string `json:"FeeBeginTime,omitnil,omitempty" name:"FeeBeginTime"`

	// <p>费用结束时间</p>
	FeeEndTime *string `json:"FeeEndTime,omitnil,omitempty" name:"FeeEndTime"`

	// <p>天数</p>
	DayDiff *string `json:"DayDiff,omitnil,omitempty" name:"DayDiff"`

	// <p>每日消耗，单位：元</p>
	DailyTotalCost *string `json:"DailyTotalCost,omitnil,omitempty" name:"DailyTotalCost"`

	// <p>订单号</p>
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// <p>代金券，单位：元</p>
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// <p>赠送金，单位：元</p>
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// <p>分成金，单位：元</p>
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// <p>支付者UIN：支付者的账号 ID，账号 ID 是用户在腾讯云的唯一账号标识</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// <p>使用者UIN：实际使用资源的账号 ID</p>
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// <p>操作者UIN：操作者账号 ID（预付费资源下单或后付费操作开通资源账号的 ID 或者角色 ID ）</p>
	OperateUin *string `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// <p>子产品编码</p>
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// <p>子产品名称：用户采购的具体产品细分类型，例如：云服务器 CVM-标准型 S1</p>
	ProductCodeName *string `json:"ProductCodeName,omitnil,omitempty" name:"ProductCodeName"`

	// <p>地域类型</p>
	RegionType *string `json:"RegionType,omitnil,omitempty" name:"RegionType"`

	// <p>地域类型名称</p>
	RegionTypeName *string `json:"RegionTypeName,omitnil,omitempty" name:"RegionTypeName"`

	// <p>扩展字段1</p>
	Extend1 *string `json:"Extend1,omitnil,omitempty" name:"Extend1"`

	// <p>扩展字段2</p>
	Extend2 *string `json:"Extend2,omitnil,omitempty" name:"Extend2"`

	// <p>扩展字段3</p>
	Extend3 *string `json:"Extend3,omitnil,omitempty" name:"Extend3"`

	// <p>扩展字段4</p>
	Extend4 *string `json:"Extend4,omitnil,omitempty" name:"Extend4"`

	// <p>扩展字段5</p>
	Extend5 *string `json:"Extend5,omitnil,omitempty" name:"Extend5"`

	// <p>实例类型</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>实例类型名称</p>
	InstanceTypeName *string `json:"InstanceTypeName,omitnil,omitempty" name:"InstanceTypeName"`

	// <p>扣费时间：结算扣费时间</p>
	PayTime *string `json:"PayTime,omitnil,omitempty" name:"PayTime"`

	// <p>可用区：资源所属可用区，如广州三区</p>
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// <p>配置描述</p>
	ComponentConfig *string `json:"ComponentConfig,omitnil,omitempty" name:"ComponentConfig"`

	// <p>标签信息</p>
	Tags *string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>待分摊金额，单位：元</p><p>剩余待分摊的折后总金额</p>
	LeftRealTotalCost *string `json:"LeftRealTotalCost,omitnil,omitempty" name:"LeftRealTotalCost"`
}

type ConsumptionSummaryTotal struct {
	// <p>折后总价，单位：元</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`
}

type ConsumptionSummaryTrend struct {
	// 趋势类型，upward上升/downward下降/none无
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>环比变化率，单位：%（百分比），取绝对值并保留两位小数</p><p>趋势值，Type为none时该字段值为null</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type CosDetailSets struct {
	// 存储桶名称
	BucketName *string `json:"BucketName,omitnil,omitempty" name:"BucketName"`

	// 用量开始时间
	DosageBeginTime *string `json:"DosageBeginTime,omitnil,omitempty" name:"DosageBeginTime"`

	// 用量结束时间
	DosageEndTime *string `json:"DosageEndTime,omitnil,omitempty" name:"DosageEndTime"`

	// 子产品名称
	SubProductCodeName *string `json:"SubProductCodeName,omitnil,omitempty" name:"SubProductCodeName"`

	// 计费项名称
	BillingItemCodeName *string `json:"BillingItemCodeName,omitnil,omitempty" name:"BillingItemCodeName"`

	// 用量
	DosageValue *string `json:"DosageValue,omitnil,omitempty" name:"DosageValue"`

	// 单位
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`
}

type CostComponentSet struct {
	// <p>组件类型名称</p>
	ComponentCodeName *string `json:"ComponentCodeName,omitnil,omitempty" name:"ComponentCodeName"`

	// <p>组件名称</p>
	ItemCodeName *string `json:"ItemCodeName,omitnil,omitempty" name:"ItemCodeName"`

	// <p>刊例价</p>
	SinglePrice *string `json:"SinglePrice,omitnil,omitempty" name:"SinglePrice"`

	// <p>刊例价单位</p>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>用量</p>
	UsedAmount *string `json:"UsedAmount,omitnil,omitempty" name:"UsedAmount"`

	// <p>用量单位</p>
	UsedAmountUnit *string `json:"UsedAmountUnit,omitnil,omitempty" name:"UsedAmountUnit"`

	// <p>原价，单位：元</p>
	Cost *string `json:"Cost,omitnil,omitempty" name:"Cost"`

	// <p>折扣</p>
	Discount *string `json:"Discount,omitnil,omitempty" name:"Discount"`

	// <p>折后价，单位：元</p>
	RealCost *string `json:"RealCost,omitnil,omitempty" name:"RealCost"`

	// <p>代金券支付金额，单位：元</p>
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// <p>现金支付金额，单位：元</p>
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// <p>赠送金支付金额，单位：元</p>
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// <p>组件类型code</p>
	ComponentCode *string `json:"ComponentCode,omitnil,omitempty" name:"ComponentCode"`

	// <p>组件名称code</p>
	ItemCode *string `json:"ItemCode,omitnil,omitempty" name:"ItemCode"`
}

type CostDetail struct {
	// <p>支付者uin</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// <p>产品名称</p>
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// <p>子产品名称</p>
	ProductCodeName *string `json:"ProductCodeName,omitnil,omitempty" name:"ProductCodeName"`

	// <p>计费模式名称</p>
	PayModeName *string `json:"PayModeName,omitnil,omitempty" name:"PayModeName"`

	// <p>项目名称</p>
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// <p>区域名称</p>
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// <p>地区名称</p>
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// <p>资源id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源名称</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>类型名称</p>
	ActionTypeName *string `json:"ActionTypeName,omitnil,omitempty" name:"ActionTypeName"`

	// <p>订单id</p>
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// <p>交易id</p>
	BillId *string `json:"BillId,omitnil,omitempty" name:"BillId"`

	// <p>费用开始时间</p>
	FeeBeginTime *string `json:"FeeBeginTime,omitnil,omitempty" name:"FeeBeginTime"`

	// <p>费用结束时间</p>
	FeeEndTime *string `json:"FeeEndTime,omitnil,omitempty" name:"FeeEndTime"`

	// <p>组件明细</p>
	ComponentSet []*CostComponentSet `json:"ComponentSet,omitnil,omitempty" name:"ComponentSet"`

	// <p>子产品名称代码</p>
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// <p>标签信息</p>
	Tags []*BillTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>操作者UIN：操作者账号 ID（预付费资源下单或后付费操作开通资源账号的 ID 或者角色 ID ）</p>
	OperateUin *string `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// <p>使用者UIN：实际使用资源的账号 ID</p>
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// <p>扣费时间：结算扣费时间</p>
	PayTime *string `json:"PayTime,omitnil,omitempty" name:"PayTime"`

	// <p>产品名称code</p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`
}

// Predefined struct for user
type CreateAllocationRuleRequestParams struct {
	// <p>公摊规则列表</p>
	RuleList *AllocationRulesSummary `json:"RuleList,omitnil,omitempty" name:"RuleList"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type CreateAllocationRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>公摊规则列表</p>
	RuleList *AllocationRulesSummary `json:"RuleList,omitnil,omitempty" name:"RuleList"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *CreateAllocationRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAllocationRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleList")
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAllocationRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAllocationRuleResponseParams struct {
	// <p>新增公摊规则ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAllocationRuleResponse struct {
	*tchttp.BaseResponse
	Response *CreateAllocationRuleResponseParams `json:"Response"`
}

func (r *CreateAllocationRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAllocationRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAllocationTagRequestParams struct {
	// <p>用户分账标签键</p>
	TagKey []*string `json:"TagKey,omitnil,omitempty" name:"TagKey"`
}

type CreateAllocationTagRequest struct {
	*tchttp.BaseRequest
	
	// <p>用户分账标签键</p>
	TagKey []*string `json:"TagKey,omitnil,omitempty" name:"TagKey"`
}

func (r *CreateAllocationTagRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAllocationTagRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TagKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAllocationTagRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAllocationTagResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAllocationTagResponse struct {
	*tchttp.BaseResponse
	Response *CreateAllocationTagResponseParams `json:"Response"`
}

func (r *CreateAllocationTagResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAllocationTagResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAllocationUnitRequestParams struct {
	// <p>新增分账单元父节点ID</p>
	ParentId *uint64 `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// <p>新增分账单元名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type CreateAllocationUnitRequest struct {
	*tchttp.BaseRequest
	
	// <p>新增分账单元父节点ID</p>
	ParentId *uint64 `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// <p>新增分账单元名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *CreateAllocationUnitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAllocationUnitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ParentId")
	delete(f, "Name")
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAllocationUnitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAllocationUnitResponseParams struct {
	// <p>新增分账单元ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>分账单元唯一标识</p>
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAllocationUnitResponse struct {
	*tchttp.BaseResponse
	Response *CreateAllocationUnitResponseParams `json:"Response"`
}

func (r *CreateAllocationUnitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAllocationUnitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBudgetRequestParams struct {
	// 预算名称
	BudgetName *string `json:"BudgetName,omitnil,omitempty" name:"BudgetName"`

	// DAY 天，MONTH 月度，QUARTER 季度 ，YEAR 年度
	CycleType *string `json:"CycleType,omitnil,omitempty" name:"CycleType"`

	// 有效期起始时间 2025-01-01(周期: 天) / 2025-01（周期: 月）
	PeriodBegin *string `json:"PeriodBegin,omitnil,omitempty" name:"PeriodBegin"`

	// 有效期结束时间  2025-12-01(周期：天)  / 2025-12（周期：月）
	PeriodEnd *string `json:"PeriodEnd,omitnil,omitempty" name:"PeriodEnd"`

	// FIX 固定预算，CYCLE 计划预算
	PlanType *string `json:"PlanType,omitnil,omitempty" name:"PlanType"`

	// 预算值额度
	// 预算计划类型为FIX(固定预算)时传定值；
	// 预算计划类型为CYCLE(计划预算)时传[{"dateDesc":"2025-07","quota":"1000"},{"dateDesc":"2025-08","quota":"2000"}]；
	BudgetQuota *string `json:"BudgetQuota,omitnil,omitempty" name:"BudgetQuota"`

	// BILL  系统账单，CONSUMPTION  消耗账单
	BillType *string `json:"BillType,omitnil,omitempty" name:"BillType"`

	// COST 原价，REAL_COST 实际费用，CASH 现金，INCENTIVE 赠送金，VOUCHER 代金券，TRANSFER 分成金，TAX 税，AMOUNT_BEFORE_TAX 现金支付(税前)
	FeeType *string `json:"FeeType,omitnil,omitempty" name:"FeeType"`

	// 阈值提醒
	WarnJson []*BudgetWarn `json:"WarnJson,omitnil,omitempty" name:"WarnJson"`

	// 预算备注
	BudgetNote *string `json:"BudgetNote,omitnil,omitempty" name:"BudgetNote"`

	// 预算维度范围条件
	DimensionsRange *BudgetConditionsForm `json:"DimensionsRange,omitnil,omitempty" name:"DimensionsRange"`

	// 波动提醒
	WaveThresholdJson []*WaveThresholdForm `json:"WaveThresholdJson,omitnil,omitempty" name:"WaveThresholdJson"`
}

type CreateBudgetRequest struct {
	*tchttp.BaseRequest
	
	// 预算名称
	BudgetName *string `json:"BudgetName,omitnil,omitempty" name:"BudgetName"`

	// DAY 天，MONTH 月度，QUARTER 季度 ，YEAR 年度
	CycleType *string `json:"CycleType,omitnil,omitempty" name:"CycleType"`

	// 有效期起始时间 2025-01-01(周期: 天) / 2025-01（周期: 月）
	PeriodBegin *string `json:"PeriodBegin,omitnil,omitempty" name:"PeriodBegin"`

	// 有效期结束时间  2025-12-01(周期：天)  / 2025-12（周期：月）
	PeriodEnd *string `json:"PeriodEnd,omitnil,omitempty" name:"PeriodEnd"`

	// FIX 固定预算，CYCLE 计划预算
	PlanType *string `json:"PlanType,omitnil,omitempty" name:"PlanType"`

	// 预算值额度
	// 预算计划类型为FIX(固定预算)时传定值；
	// 预算计划类型为CYCLE(计划预算)时传[{"dateDesc":"2025-07","quota":"1000"},{"dateDesc":"2025-08","quota":"2000"}]；
	BudgetQuota *string `json:"BudgetQuota,omitnil,omitempty" name:"BudgetQuota"`

	// BILL  系统账单，CONSUMPTION  消耗账单
	BillType *string `json:"BillType,omitnil,omitempty" name:"BillType"`

	// COST 原价，REAL_COST 实际费用，CASH 现金，INCENTIVE 赠送金，VOUCHER 代金券，TRANSFER 分成金，TAX 税，AMOUNT_BEFORE_TAX 现金支付(税前)
	FeeType *string `json:"FeeType,omitnil,omitempty" name:"FeeType"`

	// 阈值提醒
	WarnJson []*BudgetWarn `json:"WarnJson,omitnil,omitempty" name:"WarnJson"`

	// 预算备注
	BudgetNote *string `json:"BudgetNote,omitnil,omitempty" name:"BudgetNote"`

	// 预算维度范围条件
	DimensionsRange *BudgetConditionsForm `json:"DimensionsRange,omitnil,omitempty" name:"DimensionsRange"`

	// 波动提醒
	WaveThresholdJson []*WaveThresholdForm `json:"WaveThresholdJson,omitnil,omitempty" name:"WaveThresholdJson"`
}

func (r *CreateBudgetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBudgetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BudgetName")
	delete(f, "CycleType")
	delete(f, "PeriodBegin")
	delete(f, "PeriodEnd")
	delete(f, "PlanType")
	delete(f, "BudgetQuota")
	delete(f, "BillType")
	delete(f, "FeeType")
	delete(f, "WarnJson")
	delete(f, "BudgetNote")
	delete(f, "DimensionsRange")
	delete(f, "WaveThresholdJson")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateBudgetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateBudgetResponseParams struct {
	// 创建预算返回信息
	Data *BudgetInfoApiResponse `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>创建预算结果信息提示</p><p>创建成功时返回 create success；创建失败时返回对应错误信息</p>
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 返回码
	Code *int64 `json:"Code,omitnil,omitempty" name:"Code"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateBudgetResponse struct {
	*tchttp.BaseResponse
	Response *CreateBudgetResponseParams `json:"Response"`
}

func (r *CreateBudgetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateBudgetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGatherRuleRequestParams struct {
	// <p>规则所属分账单元ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>归集规则详情</p>
	RuleList *GatherRuleSummary `json:"RuleList,omitnil,omitempty" name:"RuleList"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type CreateGatherRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>规则所属分账单元ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>归集规则详情</p>
	RuleList *GatherRuleSummary `json:"RuleList,omitnil,omitempty" name:"RuleList"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *CreateGatherRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGatherRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "RuleList")
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGatherRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGatherRuleResponseParams struct {
	// <p>归集规则ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGatherRuleResponse struct {
	*tchttp.BaseResponse
	Response *CreateGatherRuleResponseParams `json:"Response"`
}

func (r *CreateGatherRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGatherRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateInstanceRequestParams struct {
	// ClientToken是一个由客户端生成的唯一的、区分大小写、不超过64个ASCII字符的字符串。例如，ClientToken=123e4567-e89b-12d3-a456-42665544****。
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// 产品一层code
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 产品二层code
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// 地域code
	RegionCode *string `json:"RegionCode,omitnil,omitempty" name:"RegionCode"`

	// 可用区code
	ZoneCode *string `json:"ZoneCode,omitnil,omitempty" name:"ZoneCode"`

	// 付费类型，取值：  PrePay：预付费
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 商品详情信息
	Parameter *string `json:"Parameter,omitnil,omitempty" name:"Parameter"`

	// 商品数量，默认取值1
	Quantity *int64 `json:"Quantity,omitnil,omitempty" name:"Quantity"`

	// 项目id，默认取0
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 新购时长，取值上限：36，默认取值1
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 新购时长单位，取值：m：按月购买，y：按年购买，默认取值m
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// 自动续费标识，取值：NOTIFY_AND_MANUAL_RENEW：手动续费，NOTIFY_AND_AUTO_RENEW：自动续费，DISABLE_NOTIFY_AND_MANUAL_RENEW：到期不续，默认取值NOTIFY_AND_MANUAL_RENEW
	RenewFlag *string `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`
}

type CreateInstanceRequest struct {
	*tchttp.BaseRequest
	
	// ClientToken是一个由客户端生成的唯一的、区分大小写、不超过64个ASCII字符的字符串。例如，ClientToken=123e4567-e89b-12d3-a456-42665544****。
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// 产品一层code
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 产品二层code
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// 地域code
	RegionCode *string `json:"RegionCode,omitnil,omitempty" name:"RegionCode"`

	// 可用区code
	ZoneCode *string `json:"ZoneCode,omitnil,omitempty" name:"ZoneCode"`

	// 付费类型，取值：  PrePay：预付费
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 商品详情信息
	Parameter *string `json:"Parameter,omitnil,omitempty" name:"Parameter"`

	// 商品数量，默认取值1
	Quantity *int64 `json:"Quantity,omitnil,omitempty" name:"Quantity"`

	// 项目id，默认取0
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 新购时长，取值上限：36，默认取值1
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 新购时长单位，取值：m：按月购买，y：按年购买，默认取值m
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// 自动续费标识，取值：NOTIFY_AND_MANUAL_RENEW：手动续费，NOTIFY_AND_AUTO_RENEW：自动续费，DISABLE_NOTIFY_AND_MANUAL_RENEW：到期不续，默认取值NOTIFY_AND_MANUAL_RENEW
	RenewFlag *string `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`
}

func (r *CreateInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClientToken")
	delete(f, "ProductCode")
	delete(f, "SubProductCode")
	delete(f, "RegionCode")
	delete(f, "ZoneCode")
	delete(f, "PayMode")
	delete(f, "Parameter")
	delete(f, "Quantity")
	delete(f, "ProjectId")
	delete(f, "Period")
	delete(f, "PeriodUnit")
	delete(f, "RenewFlag")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateInstanceResponseParams struct {
	// 订单号
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// 实例列表，商品发货延迟可能返回空
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceIdList []*string `json:"InstanceIdList,omitnil,omitempty" name:"InstanceIdList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateInstanceResponse struct {
	*tchttp.BaseResponse
	Response *CreateInstanceResponseParams `json:"Response"`
}

func (r *CreateInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DataForBudgetInfoPage struct {
	// 分页
	Pages *uint64 `json:"Pages,omitnil,omitempty" name:"Pages"`

	// 分页大小
	Size *uint64 `json:"Size,omitnil,omitempty" name:"Size"`

	// 总量
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 查询数据列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Records []*BudgetExtend `json:"Records,omitnil,omitempty" name:"Records"`

	// 当前页
	Current *uint64 `json:"Current,omitnil,omitempty" name:"Current"`
}

type DataForBudgetOperationLogPage struct {
	// 分页
	Pages *uint64 `json:"Pages,omitnil,omitempty" name:"Pages"`

	// 分页大小
	Size *uint64 `json:"Size,omitnil,omitempty" name:"Size"`

	// 总量
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 查询数据列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Records []*BudgetOperationLogEntity `json:"Records,omitnil,omitempty" name:"Records"`

	// 当前页
	Current *uint64 `json:"Current,omitnil,omitempty" name:"Current"`
}

type Deal struct {
	// 订单号
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// 订单的状态 1：未支付 2：已支付3：发货中 4：已发货 5：发货失败 6：已退款 7：已关单 8：订单过期 9：订单已失效 10：产品已失效 11：代付拒绝 12：支付中
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 支付者
	Payer *string `json:"Payer,omitnil,omitempty" name:"Payer"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 创建人
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// 实际支付金额（分）
	RealTotalCost *int64 `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 代金券抵扣金额（分）
	VoucherDecline *int64 `json:"VoucherDecline,omitnil,omitempty" name:"VoucherDecline"`

	// 项目ID
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 产品分类ID
	GoodsCategoryId *int64 `json:"GoodsCategoryId,omitnil,omitempty" name:"GoodsCategoryId"`

	// 产品详情
	ProductInfo []*ProductInfo `json:"ProductInfo,omitnil,omitempty" name:"ProductInfo"`

	// 时长
	TimeSpan *float64 `json:"TimeSpan,omitnil,omitempty" name:"TimeSpan"`

	// 时间单位
	TimeUnit *string `json:"TimeUnit,omitnil,omitempty" name:"TimeUnit"`

	// 货币单位
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// 折扣率
	Policy *float64 `json:"Policy,omitnil,omitempty" name:"Policy"`

	// 单价（分）
	Price *float64 `json:"Price,omitnil,omitempty" name:"Price"`

	// 原价（分）
	TotalCost *float64 `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`

	// 产品编码
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 子产品编码
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// 大订单号
	BigDealId *string `json:"BigDealId,omitnil,omitempty" name:"BigDealId"`

	// 退费公式
	Formula *string `json:"Formula,omitnil,omitempty" name:"Formula"`

	// 退费涉及订单信息
	RefReturnDeals *string `json:"RefReturnDeals,omitnil,omitempty" name:"RefReturnDeals"`

	// 付费模式：prePay 预付费 postPay后付费 riPay预留实例
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 交易类型
	// modifyNetworkMode 调整带宽模式
	// modifyNetworkSize 调整带宽大小
	// refund 退款
	// downgrade 降配
	// upgrade 升配
	// renew 续费
	// purchase 购买
	// preMoveOut 包年包月迁出资源
	// preMoveIn 包年包月迁入资源
	// preToPost 预付费转后付费
	// postMoveOut 按量计费迁出资源
	// postMoveIn 按量计费迁入资源
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// 产品编码中文名称
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// 子产品编码中文名称
	SubProductName *string `json:"SubProductName,omitnil,omitempty" name:"SubProductName"`

	// 订单对应的资源id, 查询参数Limit超过200，将返回null
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceId []*string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 订单对应的可用区Id
	ZoneCode *string `json:"ZoneCode,omitnil,omitempty" name:"ZoneCode"`
}

// Predefined struct for user
type DeleteAllocationRuleRequestParams struct {
	// <p>所删除公摊规则ID</p>
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type DeleteAllocationRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>所删除公摊规则ID</p>
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *DeleteAllocationRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAllocationRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleId")
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAllocationRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAllocationRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAllocationRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAllocationRuleResponseParams `json:"Response"`
}

func (r *DeleteAllocationRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAllocationRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAllocationTagRequestParams struct {
	// 用户分账标签键
	TagKey []*string `json:"TagKey,omitnil,omitempty" name:"TagKey"`
}

type DeleteAllocationTagRequest struct {
	*tchttp.BaseRequest
	
	// 用户分账标签键
	TagKey []*string `json:"TagKey,omitnil,omitempty" name:"TagKey"`
}

func (r *DeleteAllocationTagRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAllocationTagRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TagKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAllocationTagRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAllocationTagResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAllocationTagResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAllocationTagResponseParams `json:"Response"`
}

func (r *DeleteAllocationTagResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAllocationTagResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAllocationUnitRequestParams struct {
	// <p>所删除分账单元ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type DeleteAllocationUnitRequest struct {
	*tchttp.BaseRequest
	
	// <p>所删除分账单元ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *DeleteAllocationUnitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAllocationUnitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAllocationUnitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAllocationUnitResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAllocationUnitResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAllocationUnitResponseParams `json:"Response"`
}

func (r *DeleteAllocationUnitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAllocationUnitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBudgetRequestParams struct {
	// 预算项目id
	BudgetIds []*string `json:"BudgetIds,omitnil,omitempty" name:"BudgetIds"`
}

type DeleteBudgetRequest struct {
	*tchttp.BaseRequest
	
	// 预算项目id
	BudgetIds []*string `json:"BudgetIds,omitnil,omitempty" name:"BudgetIds"`
}

func (r *DeleteBudgetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBudgetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BudgetIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteBudgetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteBudgetResponseParams struct {
	// 返回删除预算项目id
	Data []*string `json:"Data,omitnil,omitempty" name:"Data"`

	// 信息提示
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 返回码
	Code *int64 `json:"Code,omitnil,omitempty" name:"Code"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteBudgetResponse struct {
	*tchttp.BaseResponse
	Response *DeleteBudgetResponseParams `json:"Response"`
}

func (r *DeleteBudgetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteBudgetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGatherRuleRequestParams struct {
	// <p>所删除归集规则ID</p>
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type DeleteGatherRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>所删除归集规则ID</p>
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *DeleteGatherRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGatherRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleId")
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGatherRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGatherRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGatherRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGatherRuleResponseParams `json:"Response"`
}

func (r *DeleteGatherRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGatherRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccountBalanceRequestParams struct {
	// <p>是否查询临时额度</p>
	TempCredit *bool `json:"TempCredit,omitnil,omitempty" name:"TempCredit"`
}

type DescribeAccountBalanceRequest struct {
	*tchttp.BaseRequest
	
	// <p>是否查询临时额度</p>
	TempCredit *bool `json:"TempCredit,omitnil,omitempty" name:"TempCredit"`
}

func (r *DescribeAccountBalanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccountBalanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TempCredit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccountBalanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccountBalanceResponseParams struct {
	// <p>接口做过变更,为兼容老接口,本字段与RealBalance相同,为当前真实可用余额,单位 分</p>
	Balance *int64 `json:"Balance,omitnil,omitempty" name:"Balance"`

	// <p>查询的用户Uin</p>
	Uin *uint64 `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>当前真实可用余额,单位 分。RealBalance=CashAccountBalance+IncomeIntoAccountBalance+PresentAccountBalance-FreezeAmount-OweAmount</p><p>单位：分</p>
	RealBalance *float64 `json:"RealBalance,omitnil,omitempty" name:"RealBalance"`

	// <p>现金账户余额,单位 分</p>
	CashAccountBalance *float64 `json:"CashAccountBalance,omitnil,omitempty" name:"CashAccountBalance"`

	// <p>收益转入账户余额,单位 分</p>
	IncomeIntoAccountBalance *float64 `json:"IncomeIntoAccountBalance,omitnil,omitempty" name:"IncomeIntoAccountBalance"`

	// <p>赠送账户余额,单位 分</p>
	PresentAccountBalance *float64 `json:"PresentAccountBalance,omitnil,omitempty" name:"PresentAccountBalance"`

	// <p>冻结金额,单位 分</p>
	FreezeAmount *float64 `json:"FreezeAmount,omitnil,omitempty" name:"FreezeAmount"`

	// <p>欠费金额,单位 分</p>
	OweAmount *float64 `json:"OweAmount,omitnil,omitempty" name:"OweAmount"`

	// <p>是否允许欠费消费</p>
	//
	// Deprecated: IsAllowArrears is deprecated.
	IsAllowArrears *bool `json:"IsAllowArrears,omitnil,omitempty" name:"IsAllowArrears"`

	// <p>是否限制信用额度</p>
	//
	// Deprecated: IsCreditLimited is deprecated.
	IsCreditLimited *bool `json:"IsCreditLimited,omitnil,omitempty" name:"IsCreditLimited"`

	// <p>信用额度,单位 分</p>
	CreditAmount *float64 `json:"CreditAmount,omitnil,omitempty" name:"CreditAmount"`

	// <p>可用信用额度,单位 分。CreditBalance=CashAccountBalance+IncomeIntoAccountBalance+PresentAccountBalance+CreditAmount-OweAmount</p><p>单位：分</p>
	CreditBalance *float64 `json:"CreditBalance,omitnil,omitempty" name:"CreditBalance"`

	// <p>真实可用信用额度,单位 分。RealCreditBalance=CreditBalance-FreezeAmount</p><p>单位：分</p>
	RealCreditBalance *float64 `json:"RealCreditBalance,omitnil,omitempty" name:"RealCreditBalance"`

	// <p>临时额度，单位 分</p>
	TempCredit *float64 `json:"TempCredit,omitnil,omitempty" name:"TempCredit"`

	// <p>临时额度详情</p>
	TempAmountInfoList []*UinTempAmountModel `json:"TempAmountInfoList,omitnil,omitempty" name:"TempAmountInfoList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccountBalanceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccountBalanceResponseParams `json:"Response"`
}

func (r *DescribeAccountBalanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccountBalanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccountWarningRequestParams struct {

}

type DescribeAccountWarningRequest struct {
	*tchttp.BaseRequest
	
}

func (r *DescribeAccountWarningRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccountWarningRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAccountWarningRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAccountWarningResponseParams struct {
	// 余额阈值（单位：国内分、国际美分）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Threshold *string `json:"Threshold,omitnil,omitempty" name:"Threshold"`

	// 是否开启余额告警 1 开启 0 关闭
	// 注意：此字段可能返回 null，表示取不到有效值。
	Open *string `json:"Open,omitnil,omitempty" name:"Open"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAccountWarningResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAccountWarningResponseParams `json:"Response"`
}

func (r *DescribeAccountWarningResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAccountWarningResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocateConditionsRequestParams struct {
	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type DescribeAllocateConditionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *DescribeAllocateConditionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocateConditionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllocateConditionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocateConditionsResponseParams struct {
	// <p>产品筛选列表</p>
	Business []*BillBusinessLink `json:"Business,omitnil,omitempty" name:"Business"`

	// <p>子产品筛选列表</p>
	Product []*BillProduct `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>组件名称筛选列表</p>
	Item []*BillItem `json:"Item,omitnil,omitempty" name:"Item"`

	// <p>地域筛选列表</p>
	Region []*BillRegion `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>实例类型筛选列表</p>
	InstanceType []*BillInstanceType `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>计费模式筛选列表</p>
	PayMode []*BillPayMode `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>项目筛选列表</p>
	Project []*BillProject `json:"Project,omitnil,omitempty" name:"Project"`

	// <p>标签筛选列表</p>
	Tag []*BillTag `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>使用者 UIN 筛选列表</p>
	OwnerUin []*BillOwnerUin `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// <p>操作者 UIN 筛选列表</p>
	OperateUin []*BillOperateUin `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// <p>交易类型筛选列表</p>
	ActionType []*BillActionType `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllocateConditionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllocateConditionsResponseParams `json:"Response"`
}

func (r *DescribeAllocateConditionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocateConditionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationBillConditionsRequestParams struct {
	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>分账单元唯一标识，用作筛选</p>
	TreeNodeUniqKeys []*string `json:"TreeNodeUniqKeys,omitnil,omitempty" name:"TreeNodeUniqKeys"`

	// <p>日期</p>
	BillDates []*string `json:"BillDates,omitnil,omitempty" name:"BillDates"`

	// <p>产品编码</p>
	BusinessCodes []*string `json:"BusinessCodes,omitnil,omitempty" name:"BusinessCodes"`

	// <p>使用者UIN</p>
	OwnerUins []*string `json:"OwnerUins,omitnil,omitempty" name:"OwnerUins"`

	// <p>操作者UIN</p>
	OperateUins []*string `json:"OperateUins,omitnil,omitempty" name:"OperateUins"`

	// <p>计费模式编码</p>
	PayModes []*string `json:"PayModes,omitnil,omitempty" name:"PayModes"`

	// <p>交易类型编码</p>
	ActionTypes []*string `json:"ActionTypes,omitnil,omitempty" name:"ActionTypes"`

	// <p>子产品编码</p>
	ProductCodes []*string `json:"ProductCodes,omitnil,omitempty" name:"ProductCodes"`

	// <p>地域ID</p>
	RegionIds []*string `json:"RegionIds,omitnil,omitempty" name:"RegionIds"`

	// <p>可用区ID</p>
	ZoneIds []*string `json:"ZoneIds,omitnil,omitempty" name:"ZoneIds"`

	// <p>实例类型编码</p>
	InstanceTypes []*string `json:"InstanceTypes,omitnil,omitempty" name:"InstanceTypes"`

	// <p>标签</p>
	Tag []*string `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>组件类型编码</p>
	ComponentCodes []*string `json:"ComponentCodes,omitnil,omitempty" name:"ComponentCodes"`

	// <p>组件名称编码</p>
	ItemCodes []*string `json:"ItemCodes,omitnil,omitempty" name:"ItemCodes"`

	// <p>模糊搜索条件</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// <p>项目id</p>
	ProjectIds []*uint64 `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>费用归集类型</p><p>枚举值：</p><ul><li>0： 分摊</li><li>1： 归集</li><li>-1： 未分配</li></ul>
	AllocationType []*int64 `json:"AllocationType,omitnil,omitempty" name:"AllocationType"`
}

type DescribeAllocationBillConditionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>分账单元唯一标识，用作筛选</p>
	TreeNodeUniqKeys []*string `json:"TreeNodeUniqKeys,omitnil,omitempty" name:"TreeNodeUniqKeys"`

	// <p>日期</p>
	BillDates []*string `json:"BillDates,omitnil,omitempty" name:"BillDates"`

	// <p>产品编码</p>
	BusinessCodes []*string `json:"BusinessCodes,omitnil,omitempty" name:"BusinessCodes"`

	// <p>使用者UIN</p>
	OwnerUins []*string `json:"OwnerUins,omitnil,omitempty" name:"OwnerUins"`

	// <p>操作者UIN</p>
	OperateUins []*string `json:"OperateUins,omitnil,omitempty" name:"OperateUins"`

	// <p>计费模式编码</p>
	PayModes []*string `json:"PayModes,omitnil,omitempty" name:"PayModes"`

	// <p>交易类型编码</p>
	ActionTypes []*string `json:"ActionTypes,omitnil,omitempty" name:"ActionTypes"`

	// <p>子产品编码</p>
	ProductCodes []*string `json:"ProductCodes,omitnil,omitempty" name:"ProductCodes"`

	// <p>地域ID</p>
	RegionIds []*string `json:"RegionIds,omitnil,omitempty" name:"RegionIds"`

	// <p>可用区ID</p>
	ZoneIds []*string `json:"ZoneIds,omitnil,omitempty" name:"ZoneIds"`

	// <p>实例类型编码</p>
	InstanceTypes []*string `json:"InstanceTypes,omitnil,omitempty" name:"InstanceTypes"`

	// <p>标签</p>
	Tag []*string `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>组件类型编码</p>
	ComponentCodes []*string `json:"ComponentCodes,omitnil,omitempty" name:"ComponentCodes"`

	// <p>组件名称编码</p>
	ItemCodes []*string `json:"ItemCodes,omitnil,omitempty" name:"ItemCodes"`

	// <p>模糊搜索条件</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// <p>项目id</p>
	ProjectIds []*uint64 `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>费用归集类型</p><p>枚举值：</p><ul><li>0： 分摊</li><li>1： 归集</li><li>-1： 未分配</li></ul>
	AllocationType []*int64 `json:"AllocationType,omitnil,omitempty" name:"AllocationType"`
}

func (r *DescribeAllocationBillConditionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationBillConditionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Month")
	delete(f, "TreeNodeUniqKeys")
	delete(f, "BillDates")
	delete(f, "BusinessCodes")
	delete(f, "OwnerUins")
	delete(f, "OperateUins")
	delete(f, "PayModes")
	delete(f, "ActionTypes")
	delete(f, "ProductCodes")
	delete(f, "RegionIds")
	delete(f, "ZoneIds")
	delete(f, "InstanceTypes")
	delete(f, "Tag")
	delete(f, "ComponentCodes")
	delete(f, "ItemCodes")
	delete(f, "SearchKey")
	delete(f, "ProjectIds")
	delete(f, "AllocationType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllocationBillConditionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationBillConditionsResponseParams struct {
	// <p>产品筛选列表</p>
	Business []*BillBusiness `json:"Business,omitnil,omitempty" name:"Business"`

	// <p>子产品筛选列表</p>
	Product []*BillProduct `json:"Product,omitnil,omitempty" name:"Product"`

	// <p>组件名称筛选列表</p>
	Item []*BillItem `json:"Item,omitnil,omitempty" name:"Item"`

	// <p>地域筛选列表</p>
	Region []*BillRegion `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>实例类型筛选列表</p>
	InstanceType []*BillInstanceType `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>计费模式筛选列表</p>
	PayMode []*BillPayMode `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>项目筛选列表</p>
	Project []*BillProject `json:"Project,omitnil,omitempty" name:"Project"`

	// <p>标签筛选列表</p>
	Tag []*BillTag `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>使用者 UIN 筛选列表</p>
	OwnerUin []*BillOwnerUin `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// <p>操作者 UIN 筛选列表</p>
	OperateUin []*BillOperateUin `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// <p>日期筛选列表</p>
	BillDay []*BillDays `json:"BillDay,omitnil,omitempty" name:"BillDay"`

	// <p>交易类型筛选列表</p>
	ActionType []*BillActionType `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>组件类型筛选列表</p>
	Component []*BillComponent `json:"Component,omitnil,omitempty" name:"Component"`

	// <p>可用区筛选列表</p>
	Zone []*BillZoneId `json:"Zone,omitnil,omitempty" name:"Zone"`

	// <p>分账单元筛选列表</p>
	AllocationTreeNode []*AllocationTreeNode `json:"AllocationTreeNode,omitnil,omitempty" name:"AllocationTreeNode"`

	// <p>分账标签键</p>
	TagKey []*string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllocationBillConditionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllocationBillConditionsResponseParams `json:"Response"`
}

func (r *DescribeAllocationBillConditionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationBillConditionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationBillDetailRequestParams struct {
	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，以此类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>分账单元唯一标识，用作筛选</p>
	TreeNodeUniqKeys []*string `json:"TreeNodeUniqKeys,omitnil,omitempty" name:"TreeNodeUniqKeys"`

	// <p>排序字段，枚举值如下：<br>RiTimeSpan - 预留实例抵扣时长<br>ExtendPayAmount1 - 预留实例抵扣组件原价<br>RealCost - 折后总价<br>CashPayAmount - 现金金额<br>VoucherPayAmount - 代金券金额<br>IncentivePayAmount - 赠送金金额<br>TransferPayAmount -分成金金额<br>Cost - 组件原价</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>排序类型，枚举值如下：<br>asc - 升序<br>desc - 降序</p>
	SortType *string `json:"SortType,omitnil,omitempty" name:"SortType"`

	// <p>产品编码，用作筛选</p>
	BusinessCodes []*string `json:"BusinessCodes,omitnil,omitempty" name:"BusinessCodes"`

	// <p>使用者UIN，用作筛选</p>
	OwnerUins []*string `json:"OwnerUins,omitnil,omitempty" name:"OwnerUins"`

	// <p>操作者UIN，用作筛选</p>
	OperateUins []*string `json:"OperateUins,omitnil,omitempty" name:"OperateUins"`

	// <p>计费模式编码，用作筛选</p>
	PayModes []*string `json:"PayModes,omitnil,omitempty" name:"PayModes"`

	// <p>交易类型编码，用作筛选</p>
	ActionTypes []*string `json:"ActionTypes,omitnil,omitempty" name:"ActionTypes"`

	// <p>子产品编码，用作筛选</p>
	ProductCodes []*string `json:"ProductCodes,omitnil,omitempty" name:"ProductCodes"`

	// <p>地域ID，用作筛选</p>
	RegionIds []*string `json:"RegionIds,omitnil,omitempty" name:"RegionIds"`

	// <p>可用区ID，用作筛选</p>
	ZoneIds []*string `json:"ZoneIds,omitnil,omitempty" name:"ZoneIds"`

	// <p>实例类型编码，用作筛选</p>
	InstanceTypes []*string `json:"InstanceTypes,omitnil,omitempty" name:"InstanceTypes"`

	// <p>标签，用作筛选</p>
	Tag []*string `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>组件类型编码，用作筛选</p>
	ComponentCodes []*string `json:"ComponentCodes,omitnil,omitempty" name:"ComponentCodes"`

	// <p>组件名称编码，用作筛选</p>
	ItemCodes []*string `json:"ItemCodes,omitnil,omitempty" name:"ItemCodes"`

	// <p>模糊搜索：支持标签、资源id、资源别名</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// <p>项目ID，用作筛选</p>
	ProjectIds []*uint64 `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`
}

type DescribeAllocationBillDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，以此类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>分账单元唯一标识，用作筛选</p>
	TreeNodeUniqKeys []*string `json:"TreeNodeUniqKeys,omitnil,omitempty" name:"TreeNodeUniqKeys"`

	// <p>排序字段，枚举值如下：<br>RiTimeSpan - 预留实例抵扣时长<br>ExtendPayAmount1 - 预留实例抵扣组件原价<br>RealCost - 折后总价<br>CashPayAmount - 现金金额<br>VoucherPayAmount - 代金券金额<br>IncentivePayAmount - 赠送金金额<br>TransferPayAmount -分成金金额<br>Cost - 组件原价</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>排序类型，枚举值如下：<br>asc - 升序<br>desc - 降序</p>
	SortType *string `json:"SortType,omitnil,omitempty" name:"SortType"`

	// <p>产品编码，用作筛选</p>
	BusinessCodes []*string `json:"BusinessCodes,omitnil,omitempty" name:"BusinessCodes"`

	// <p>使用者UIN，用作筛选</p>
	OwnerUins []*string `json:"OwnerUins,omitnil,omitempty" name:"OwnerUins"`

	// <p>操作者UIN，用作筛选</p>
	OperateUins []*string `json:"OperateUins,omitnil,omitempty" name:"OperateUins"`

	// <p>计费模式编码，用作筛选</p>
	PayModes []*string `json:"PayModes,omitnil,omitempty" name:"PayModes"`

	// <p>交易类型编码，用作筛选</p>
	ActionTypes []*string `json:"ActionTypes,omitnil,omitempty" name:"ActionTypes"`

	// <p>子产品编码，用作筛选</p>
	ProductCodes []*string `json:"ProductCodes,omitnil,omitempty" name:"ProductCodes"`

	// <p>地域ID，用作筛选</p>
	RegionIds []*string `json:"RegionIds,omitnil,omitempty" name:"RegionIds"`

	// <p>可用区ID，用作筛选</p>
	ZoneIds []*string `json:"ZoneIds,omitnil,omitempty" name:"ZoneIds"`

	// <p>实例类型编码，用作筛选</p>
	InstanceTypes []*string `json:"InstanceTypes,omitnil,omitempty" name:"InstanceTypes"`

	// <p>标签，用作筛选</p>
	Tag []*string `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>组件类型编码，用作筛选</p>
	ComponentCodes []*string `json:"ComponentCodes,omitnil,omitempty" name:"ComponentCodes"`

	// <p>组件名称编码，用作筛选</p>
	ItemCodes []*string `json:"ItemCodes,omitnil,omitempty" name:"ItemCodes"`

	// <p>模糊搜索：支持标签、资源id、资源别名</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// <p>项目ID，用作筛选</p>
	ProjectIds []*uint64 `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`
}

func (r *DescribeAllocationBillDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationBillDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Month")
	delete(f, "TreeNodeUniqKeys")
	delete(f, "Sort")
	delete(f, "SortType")
	delete(f, "BusinessCodes")
	delete(f, "OwnerUins")
	delete(f, "OperateUins")
	delete(f, "PayModes")
	delete(f, "ActionTypes")
	delete(f, "ProductCodes")
	delete(f, "RegionIds")
	delete(f, "ZoneIds")
	delete(f, "InstanceTypes")
	delete(f, "Tag")
	delete(f, "ComponentCodes")
	delete(f, "ItemCodes")
	delete(f, "SearchKey")
	delete(f, "ProjectIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllocationBillDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationBillDetailResponseParams struct {
	// <p>总条数</p>
	RecordNum *uint64 `json:"RecordNum,omitnil,omitempty" name:"RecordNum"`

	// <p>分账账单概览金额汇总</p>
	Total *AllocationOverviewTotal `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>分账账单明细</p>
	Detail []*AllocationDetail `json:"Detail,omitnil,omitempty" name:"Detail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllocationBillDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllocationBillDetailResponseParams `json:"Response"`
}

func (r *DescribeAllocationBillDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationBillDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationMonthOverviewRequestParams struct {
	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type DescribeAllocationMonthOverviewRequest struct {
	*tchttp.BaseRequest
	
	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *DescribeAllocationMonthOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationMonthOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllocationMonthOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationMonthOverviewResponseParams struct {
	// <p>分账账单月概览详情</p>
	Detail []*AllocationOverviewNode `json:"Detail,omitnil,omitempty" name:"Detail"`

	// <p>分账账单概览金额汇总</p>
	Total *AllocationOverviewTotal `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllocationMonthOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllocationMonthOverviewResponseParams `json:"Response"`
}

func (r *DescribeAllocationMonthOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationMonthOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationOverviewRequestParams struct {
	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，以此类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>统计周期，枚举值如下<br>month - 月<br>day - 日</p>
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>分账单元唯一标识，用作筛选</p>
	TreeNodeUniqKeys []*string `json:"TreeNodeUniqKeys,omitnil,omitempty" name:"TreeNodeUniqKeys"`

	// <p>排序字段，枚举值如下：<br>GatherCashPayAmount - 归集费用(现金)<br>GatherVoucherPayAmount- 归集费用(优惠券)<br>GatherIncentivePayAmount -  归集费用(赠送金)<br>GatherTransferPayAmount - 归集费用(分成金)<br>AllocateCashPayAmount - 分摊费用(现金)<br>AllocateVoucherPayAmount - 分摊费用(优惠券)<br>AllocateIncentivePayAmount - 分摊费用(赠送金)<br>AllocateTransferPayAmount - 分摊费用(分成金)<br>TotalCashPayAmount - 合计费用(现金)<br>TotalVoucherPayAmount - 合计费用(优惠券)<br>TotalIncentivePayAmount - 合计费用(赠送金)<br>TotalTransferPayAmount - 合计费用(分成金)<br>GatherRealCost - 归集费用(折后总额)<br>AllocateRealCost - 分摊费用(折后总额)<br>RealTotalCost - 合计费用(折后总额)<br>Ratio  - 占比(折后总额)</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>排序类型，枚举值如下：<br>asc - 升序<br>desc - 降序</p>
	SortType *string `json:"SortType,omitnil,omitempty" name:"SortType"`

	// <p>日期，用作筛选</p>
	BillDates []*string `json:"BillDates,omitnil,omitempty" name:"BillDates"`
}

type DescribeAllocationOverviewRequest struct {
	*tchttp.BaseRequest
	
	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，以此类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>统计周期，枚举值如下<br>month - 月<br>day - 日</p>
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>分账单元唯一标识，用作筛选</p>
	TreeNodeUniqKeys []*string `json:"TreeNodeUniqKeys,omitnil,omitempty" name:"TreeNodeUniqKeys"`

	// <p>排序字段，枚举值如下：<br>GatherCashPayAmount - 归集费用(现金)<br>GatherVoucherPayAmount- 归集费用(优惠券)<br>GatherIncentivePayAmount -  归集费用(赠送金)<br>GatherTransferPayAmount - 归集费用(分成金)<br>AllocateCashPayAmount - 分摊费用(现金)<br>AllocateVoucherPayAmount - 分摊费用(优惠券)<br>AllocateIncentivePayAmount - 分摊费用(赠送金)<br>AllocateTransferPayAmount - 分摊费用(分成金)<br>TotalCashPayAmount - 合计费用(现金)<br>TotalVoucherPayAmount - 合计费用(优惠券)<br>TotalIncentivePayAmount - 合计费用(赠送金)<br>TotalTransferPayAmount - 合计费用(分成金)<br>GatherRealCost - 归集费用(折后总额)<br>AllocateRealCost - 分摊费用(折后总额)<br>RealTotalCost - 合计费用(折后总额)<br>Ratio  - 占比(折后总额)</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>排序类型，枚举值如下：<br>asc - 升序<br>desc - 降序</p>
	SortType *string `json:"SortType,omitnil,omitempty" name:"SortType"`

	// <p>日期，用作筛选</p>
	BillDates []*string `json:"BillDates,omitnil,omitempty" name:"BillDates"`
}

func (r *DescribeAllocationOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Month")
	delete(f, "PeriodType")
	delete(f, "TreeNodeUniqKeys")
	delete(f, "Sort")
	delete(f, "SortType")
	delete(f, "BillDates")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllocationOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationOverviewResponseParams struct {
	// <p>总条数</p>
	RecordNum *uint64 `json:"RecordNum,omitnil,omitempty" name:"RecordNum"`

	// <p>分账账单概览金额汇总</p>
	Total *AllocationOverviewTotal `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>分账概览明细</p>
	Detail []*AllocationOverviewDetail `json:"Detail,omitnil,omitempty" name:"Detail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllocationOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllocationOverviewResponseParams `json:"Response"`
}

func (r *DescribeAllocationOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationRuleDetailRequestParams struct {
	// <p>所查询公摊规则ID</p>
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type DescribeAllocationRuleDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>所查询公摊规则ID</p>
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *DescribeAllocationRuleDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationRuleDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleId")
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllocationRuleDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationRuleDetailResponseParams struct {
	// <p>公摊规则ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>公摊规则所属UIN</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>公摊规则名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>公摊策略类型，枚举值如下：<br>1 - 自定义分摊占比<br>2 - 等比分摊<br>3 - 按占比分摊</p>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>公摊规则表达式</p>
	RuleDetail *AllocationRuleExpression `json:"RuleDetail,omitnil,omitempty" name:"RuleDetail"`

	// <p>公摊比例表达式，Type为1和2时返回</p>
	RatioDetail []*AllocationRationExpression `json:"RatioDetail,omitnil,omitempty" name:"RatioDetail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllocationRuleDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllocationRuleDetailResponseParams `json:"Response"`
}

func (r *DescribeAllocationRuleDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationRuleDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationRuleSummaryRequestParams struct {
	// <p>每次获取数据量，最大值1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>公摊策略类型，用于筛选。<br>枚举值如下：<br>1 - 自定义分摊占比<br>2 - 等比分摊<br>3 - 按占比分摊</p>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>公摊规则名称或分账单元名称，用于模糊筛选。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type DescribeAllocationRuleSummaryRequest struct {
	*tchttp.BaseRequest
	
	// <p>每次获取数据量，最大值1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>公摊策略类型，用于筛选。<br>枚举值如下：<br>1 - 自定义分摊占比<br>2 - 等比分摊<br>3 - 按占比分摊</p>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>公摊规则名称或分账单元名称，用于模糊筛选。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *DescribeAllocationRuleSummaryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationRuleSummaryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Month")
	delete(f, "Type")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllocationRuleSummaryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationRuleSummaryResponseParams struct {
	// <p>公摊规则表达式</p>
	RuleList []*AllocationRuleOverview `json:"RuleList,omitnil,omitempty" name:"RuleList"`

	// <p>规则总数</p>
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllocationRuleSummaryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllocationRuleSummaryResponseParams `json:"Response"`
}

func (r *DescribeAllocationRuleSummaryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationRuleSummaryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationSummaryByBusinessRequestParams struct {
	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，以此类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>统计周期，枚举值如下<br>month - 月<br>day - 日</p>
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>分账单元唯一标识，用作筛选</p>
	TreeNodeUniqKeys []*string `json:"TreeNodeUniqKeys,omitnil,omitempty" name:"TreeNodeUniqKeys"`

	// <p>排序类型，枚举值如下：<br>asc - 升序<br>desc - 降序</p>
	SortType *string `json:"SortType,omitnil,omitempty" name:"SortType"`

	// <p>排序字段，枚举值如下：<br>GatherCashPayAmount - 归集费用(现金)<br>GatherVoucherPayAmount- 归集费用(优惠券)<br>GatherIncentivePayAmount - 归集费用(赠送金)<br>GatherTransferPayAmount - 归集费用(分成金)<br>AllocateCashPayAmount - 分摊费用(现金)<br>AllocateVoucherPayAmount - 分摊费用(优惠券)<br>AllocateIncentivePayAmount - 分摊费用(赠送金)<br>AllocateTransferPayAmount - 分摊费用(分成金)<br>TotalCashPayAmount - 合计费用(现金)<br>TotalVoucherPayAmount - 合计费用(优惠券)<br>TotalIncentivePayAmount - 合计费用(赠送金)<br>TotalTransferPayAmount - 合计费用(分成金)<br>GatherRealCost - 归集费用(折后总额)<br>AllocateRealCost - 分摊费用(折后总额)<br>RealTotalCost - 合计费用(折后总额)<br>BusinessCode - 产品代码<br>Ratio - 占比(折后总额)<br>Trend - 环比(折后总额)</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>日期，用作筛选，PeriodType=day时可传</p>
	BillDates []*string `json:"BillDates,omitnil,omitempty" name:"BillDates"`

	// <p>产品编码，用作筛选</p>
	BusinessCodes []*string `json:"BusinessCodes,omitnil,omitempty" name:"BusinessCodes"`

	// <p>模糊搜索条件</p>
	//
	// Deprecated: SearchKey is deprecated.
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`
}

type DescribeAllocationSummaryByBusinessRequest struct {
	*tchttp.BaseRequest
	
	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，以此类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>统计周期，枚举值如下<br>month - 月<br>day - 日</p>
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>分账单元唯一标识，用作筛选</p>
	TreeNodeUniqKeys []*string `json:"TreeNodeUniqKeys,omitnil,omitempty" name:"TreeNodeUniqKeys"`

	// <p>排序类型，枚举值如下：<br>asc - 升序<br>desc - 降序</p>
	SortType *string `json:"SortType,omitnil,omitempty" name:"SortType"`

	// <p>排序字段，枚举值如下：<br>GatherCashPayAmount - 归集费用(现金)<br>GatherVoucherPayAmount- 归集费用(优惠券)<br>GatherIncentivePayAmount - 归集费用(赠送金)<br>GatherTransferPayAmount - 归集费用(分成金)<br>AllocateCashPayAmount - 分摊费用(现金)<br>AllocateVoucherPayAmount - 分摊费用(优惠券)<br>AllocateIncentivePayAmount - 分摊费用(赠送金)<br>AllocateTransferPayAmount - 分摊费用(分成金)<br>TotalCashPayAmount - 合计费用(现金)<br>TotalVoucherPayAmount - 合计费用(优惠券)<br>TotalIncentivePayAmount - 合计费用(赠送金)<br>TotalTransferPayAmount - 合计费用(分成金)<br>GatherRealCost - 归集费用(折后总额)<br>AllocateRealCost - 分摊费用(折后总额)<br>RealTotalCost - 合计费用(折后总额)<br>BusinessCode - 产品代码<br>Ratio - 占比(折后总额)<br>Trend - 环比(折后总额)</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>日期，用作筛选，PeriodType=day时可传</p>
	BillDates []*string `json:"BillDates,omitnil,omitempty" name:"BillDates"`

	// <p>产品编码，用作筛选</p>
	BusinessCodes []*string `json:"BusinessCodes,omitnil,omitempty" name:"BusinessCodes"`

	// <p>模糊搜索条件</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`
}

func (r *DescribeAllocationSummaryByBusinessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationSummaryByBusinessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Month")
	delete(f, "PeriodType")
	delete(f, "TreeNodeUniqKeys")
	delete(f, "SortType")
	delete(f, "Sort")
	delete(f, "BillDates")
	delete(f, "BusinessCodes")
	delete(f, "SearchKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllocationSummaryByBusinessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationSummaryByBusinessResponseParams struct {
	// <p>总条数</p>
	RecordNum *uint64 `json:"RecordNum,omitnil,omitempty" name:"RecordNum"`

	// <p>分账账单概览金额汇总</p>
	Total *AllocationOverviewTotal `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>分账账单按产品汇总明细</p>
	Detail []*AllocationSummaryByBusiness `json:"Detail,omitnil,omitempty" name:"Detail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllocationSummaryByBusinessResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllocationSummaryByBusinessResponseParams `json:"Response"`
}

func (r *DescribeAllocationSummaryByBusinessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationSummaryByBusinessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationSummaryByItemRequestParams struct {
	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，以此类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>统计周期，枚举值如下<br>month - 月<br>day - 日</p>
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>分账单元唯一标识，用作筛选</p>
	TreeNodeUniqKeys []*string `json:"TreeNodeUniqKeys,omitnil,omitempty" name:"TreeNodeUniqKeys"`

	// <p>排序字段，枚举值如下：<br>RiTimeSpan - 预留实例抵扣时长<br>ExtendPayAmount1 - 预留实例抵扣组件原价<br>RealCost - 折后总价<br>CashPayAmount - 现金金额<br>VoucherPayAmount - 代金券金额<br>IncentivePayAmount - 赠送金金额<br>TransferPayAmount -分成金金额<br>Cost - 组件原价</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>排序类型，枚举值如下：<br>asc - 升序<br>desc - 降序</p>
	SortType *string `json:"SortType,omitnil,omitempty" name:"SortType"`

	// <p>日期，用作筛选</p>
	BillDates []*string `json:"BillDates,omitnil,omitempty" name:"BillDates"`

	// <p>产品编码，用作筛选</p>
	BusinessCodes []*string `json:"BusinessCodes,omitnil,omitempty" name:"BusinessCodes"`

	// <p>使用者UIN，用作筛选</p>
	OwnerUins []*string `json:"OwnerUins,omitnil,omitempty" name:"OwnerUins"`

	// <p>操作者UIN，用作筛选</p>
	OperateUins []*string `json:"OperateUins,omitnil,omitempty" name:"OperateUins"`

	// <p>计费模式编码，用作筛选</p>
	PayModes []*string `json:"PayModes,omitnil,omitempty" name:"PayModes"`

	// <p>交易类型编码，用作筛选</p>
	ActionTypes []*string `json:"ActionTypes,omitnil,omitempty" name:"ActionTypes"`

	// <p>子产品编码，用作筛选</p>
	ProductCodes []*string `json:"ProductCodes,omitnil,omitempty" name:"ProductCodes"`

	// <p>地域ID，用作筛选。可通过 DescribeAllocationBillConditions 接口返回的 Region 地域筛选列表获取，或在控制台地域列表查看</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/555/104185">DescribeAllocationBillConditions</a></p>
	RegionIds []*string `json:"RegionIds,omitnil,omitempty" name:"RegionIds"`

	// <p>可用区ID，用作筛选。可通过 DescribeAllocationBillConditions 接口返回的 Zone 可用区筛选列表获取，或在控制台可用区列表查看</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/555/104185">DescribeAllocationBillConditions</a></p>
	ZoneIds []*string `json:"ZoneIds,omitnil,omitempty" name:"ZoneIds"`

	// <p>实例类型编码，用作筛选</p>
	InstanceTypes []*string `json:"InstanceTypes,omitnil,omitempty" name:"InstanceTypes"`

	// <p>标签，用作筛选</p>
	Tag []*string `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>组件类型编码，用作筛选</p>
	ComponentCodes []*string `json:"ComponentCodes,omitnil,omitempty" name:"ComponentCodes"`

	// <p>组件名称编码，用作筛选</p>
	ItemCodes []*string `json:"ItemCodes,omitnil,omitempty" name:"ItemCodes"`

	// <p>模糊搜索：支持标签、资源id、资源别名</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// <p>项目ID，用作筛选</p>
	ProjectIds []*uint64 `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>费用归集类型，枚举值如下：<br>0 - 分摊<br>1 - 归集<br>-1 - 未分配</p>
	AllocationType []*int64 `json:"AllocationType,omitnil,omitempty" name:"AllocationType"`
}

type DescribeAllocationSummaryByItemRequest struct {
	*tchttp.BaseRequest
	
	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，以此类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>统计周期，枚举值如下<br>month - 月<br>day - 日</p>
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>分账单元唯一标识，用作筛选</p>
	TreeNodeUniqKeys []*string `json:"TreeNodeUniqKeys,omitnil,omitempty" name:"TreeNodeUniqKeys"`

	// <p>排序字段，枚举值如下：<br>RiTimeSpan - 预留实例抵扣时长<br>ExtendPayAmount1 - 预留实例抵扣组件原价<br>RealCost - 折后总价<br>CashPayAmount - 现金金额<br>VoucherPayAmount - 代金券金额<br>IncentivePayAmount - 赠送金金额<br>TransferPayAmount -分成金金额<br>Cost - 组件原价</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>排序类型，枚举值如下：<br>asc - 升序<br>desc - 降序</p>
	SortType *string `json:"SortType,omitnil,omitempty" name:"SortType"`

	// <p>日期，用作筛选</p>
	BillDates []*string `json:"BillDates,omitnil,omitempty" name:"BillDates"`

	// <p>产品编码，用作筛选</p>
	BusinessCodes []*string `json:"BusinessCodes,omitnil,omitempty" name:"BusinessCodes"`

	// <p>使用者UIN，用作筛选</p>
	OwnerUins []*string `json:"OwnerUins,omitnil,omitempty" name:"OwnerUins"`

	// <p>操作者UIN，用作筛选</p>
	OperateUins []*string `json:"OperateUins,omitnil,omitempty" name:"OperateUins"`

	// <p>计费模式编码，用作筛选</p>
	PayModes []*string `json:"PayModes,omitnil,omitempty" name:"PayModes"`

	// <p>交易类型编码，用作筛选</p>
	ActionTypes []*string `json:"ActionTypes,omitnil,omitempty" name:"ActionTypes"`

	// <p>子产品编码，用作筛选</p>
	ProductCodes []*string `json:"ProductCodes,omitnil,omitempty" name:"ProductCodes"`

	// <p>地域ID，用作筛选。可通过 DescribeAllocationBillConditions 接口返回的 Region 地域筛选列表获取，或在控制台地域列表查看</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/555/104185">DescribeAllocationBillConditions</a></p>
	RegionIds []*string `json:"RegionIds,omitnil,omitempty" name:"RegionIds"`

	// <p>可用区ID，用作筛选。可通过 DescribeAllocationBillConditions 接口返回的 Zone 可用区筛选列表获取，或在控制台可用区列表查看</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/555/104185">DescribeAllocationBillConditions</a></p>
	ZoneIds []*string `json:"ZoneIds,omitnil,omitempty" name:"ZoneIds"`

	// <p>实例类型编码，用作筛选</p>
	InstanceTypes []*string `json:"InstanceTypes,omitnil,omitempty" name:"InstanceTypes"`

	// <p>标签，用作筛选</p>
	Tag []*string `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>组件类型编码，用作筛选</p>
	ComponentCodes []*string `json:"ComponentCodes,omitnil,omitempty" name:"ComponentCodes"`

	// <p>组件名称编码，用作筛选</p>
	ItemCodes []*string `json:"ItemCodes,omitnil,omitempty" name:"ItemCodes"`

	// <p>模糊搜索：支持标签、资源id、资源别名</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// <p>项目ID，用作筛选</p>
	ProjectIds []*uint64 `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>费用归集类型，枚举值如下：<br>0 - 分摊<br>1 - 归集<br>-1 - 未分配</p>
	AllocationType []*int64 `json:"AllocationType,omitnil,omitempty" name:"AllocationType"`
}

func (r *DescribeAllocationSummaryByItemRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationSummaryByItemRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Month")
	delete(f, "PeriodType")
	delete(f, "TreeNodeUniqKeys")
	delete(f, "Sort")
	delete(f, "SortType")
	delete(f, "BillDates")
	delete(f, "BusinessCodes")
	delete(f, "OwnerUins")
	delete(f, "OperateUins")
	delete(f, "PayModes")
	delete(f, "ActionTypes")
	delete(f, "ProductCodes")
	delete(f, "RegionIds")
	delete(f, "ZoneIds")
	delete(f, "InstanceTypes")
	delete(f, "Tag")
	delete(f, "ComponentCodes")
	delete(f, "ItemCodes")
	delete(f, "SearchKey")
	delete(f, "ProjectIds")
	delete(f, "AllocationType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllocationSummaryByItemRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationSummaryByItemResponseParams struct {
	// <p>总条数</p>
	RecordNum *uint64 `json:"RecordNum,omitnil,omitempty" name:"RecordNum"`

	// <p>分账账单概览金额汇总</p>
	Total *AllocationOverviewTotal `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>分账账单按组件汇总明细</p>
	Detail []*AllocationSummaryByItem `json:"Detail,omitnil,omitempty" name:"Detail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllocationSummaryByItemResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllocationSummaryByItemResponseParams `json:"Response"`
}

func (r *DescribeAllocationSummaryByItemResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationSummaryByItemResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationSummaryByResourceRequestParams struct {
	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，以此类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>统计周期，枚举值如下<br>month - 月<br>day - 日</p>
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>分账单元唯一标识，用作筛选</p>
	TreeNodeUniqKeys []*string `json:"TreeNodeUniqKeys,omitnil,omitempty" name:"TreeNodeUniqKeys"`

	// <p>排序字段，枚举值如下：<br>RiTimeSpan - 预留实例抵扣时长<br>ExtendPayAmount1 - 预留实例抵扣组件原价<br>RealCost - 折后总价<br>CashPayAmount - 现金金额<br>VoucherPayAmount - 代金券金额<br>IncentivePayAmount - 赠送金金额<br>TransferPayAmount -分成金金额<br>Cost - 组件原价</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>排序类型，枚举值如下：<br>asc - 升序<br>desc - 降序</p>
	SortType *string `json:"SortType,omitnil,omitempty" name:"SortType"`

	// <p>日期，用作筛选</p>
	BillDates []*string `json:"BillDates,omitnil,omitempty" name:"BillDates"`

	// <p>产品编码，用作筛选</p>
	BusinessCodes []*string `json:"BusinessCodes,omitnil,omitempty" name:"BusinessCodes"`

	// <p>使用者UIN，用作筛选</p>
	OwnerUins []*string `json:"OwnerUins,omitnil,omitempty" name:"OwnerUins"`

	// <p>操作者UIN，用作筛选</p>
	OperateUins []*string `json:"OperateUins,omitnil,omitempty" name:"OperateUins"`

	// <p>计费模式编码，用作筛选</p>
	PayModes []*string `json:"PayModes,omitnil,omitempty" name:"PayModes"`

	// <p>交易类型编码，用作筛选</p>
	ActionTypes []*string `json:"ActionTypes,omitnil,omitempty" name:"ActionTypes"`

	// <p>子产品编码，用作筛选</p>
	ProductCodes []*string `json:"ProductCodes,omitnil,omitempty" name:"ProductCodes"`

	// <p>地域ID，用作筛选。可通过 DescribeAllocationBillConditions 接口返回的 Region 地域筛选列表获取，或在控制台地域列表查看</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/555/104185">DescribeAllocationBillConditions</a></p>
	RegionIds []*string `json:"RegionIds,omitnil,omitempty" name:"RegionIds"`

	// <p>可用区ID，用作筛选。可通过 DescribeAllocationBillConditions 接口返回的 Zone 可用区筛选列表获取，或在控制台可用区列表查看</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/555/104185">DescribeAllocationBillConditions</a></p>
	ZoneIds []*string `json:"ZoneIds,omitnil,omitempty" name:"ZoneIds"`

	// <p>实例类型编码，用作筛选</p>
	InstanceTypes []*string `json:"InstanceTypes,omitnil,omitempty" name:"InstanceTypes"`

	// <p>标签，用作筛选</p>
	Tag []*string `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>模糊搜索：支持标签、资源id、资源别名</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// <p>项目ID，用作筛选</p>
	ProjectIds []*uint64 `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>费用归集类型，枚举值如下：<br>0 - 分摊<br>1 - 归集<br>-1 -  未分配</p>
	AllocationType []*int64 `json:"AllocationType,omitnil,omitempty" name:"AllocationType"`
}

type DescribeAllocationSummaryByResourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，以此类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>统计周期，枚举值如下<br>month - 月<br>day - 日</p>
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>分账单元唯一标识，用作筛选</p>
	TreeNodeUniqKeys []*string `json:"TreeNodeUniqKeys,omitnil,omitempty" name:"TreeNodeUniqKeys"`

	// <p>排序字段，枚举值如下：<br>RiTimeSpan - 预留实例抵扣时长<br>ExtendPayAmount1 - 预留实例抵扣组件原价<br>RealCost - 折后总价<br>CashPayAmount - 现金金额<br>VoucherPayAmount - 代金券金额<br>IncentivePayAmount - 赠送金金额<br>TransferPayAmount -分成金金额<br>Cost - 组件原价</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>排序类型，枚举值如下：<br>asc - 升序<br>desc - 降序</p>
	SortType *string `json:"SortType,omitnil,omitempty" name:"SortType"`

	// <p>日期，用作筛选</p>
	BillDates []*string `json:"BillDates,omitnil,omitempty" name:"BillDates"`

	// <p>产品编码，用作筛选</p>
	BusinessCodes []*string `json:"BusinessCodes,omitnil,omitempty" name:"BusinessCodes"`

	// <p>使用者UIN，用作筛选</p>
	OwnerUins []*string `json:"OwnerUins,omitnil,omitempty" name:"OwnerUins"`

	// <p>操作者UIN，用作筛选</p>
	OperateUins []*string `json:"OperateUins,omitnil,omitempty" name:"OperateUins"`

	// <p>计费模式编码，用作筛选</p>
	PayModes []*string `json:"PayModes,omitnil,omitempty" name:"PayModes"`

	// <p>交易类型编码，用作筛选</p>
	ActionTypes []*string `json:"ActionTypes,omitnil,omitempty" name:"ActionTypes"`

	// <p>子产品编码，用作筛选</p>
	ProductCodes []*string `json:"ProductCodes,omitnil,omitempty" name:"ProductCodes"`

	// <p>地域ID，用作筛选。可通过 DescribeAllocationBillConditions 接口返回的 Region 地域筛选列表获取，或在控制台地域列表查看</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/555/104185">DescribeAllocationBillConditions</a></p>
	RegionIds []*string `json:"RegionIds,omitnil,omitempty" name:"RegionIds"`

	// <p>可用区ID，用作筛选。可通过 DescribeAllocationBillConditions 接口返回的 Zone 可用区筛选列表获取，或在控制台可用区列表查看</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/555/104185">DescribeAllocationBillConditions</a></p>
	ZoneIds []*string `json:"ZoneIds,omitnil,omitempty" name:"ZoneIds"`

	// <p>实例类型编码，用作筛选</p>
	InstanceTypes []*string `json:"InstanceTypes,omitnil,omitempty" name:"InstanceTypes"`

	// <p>标签，用作筛选</p>
	Tag []*string `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>模糊搜索：支持标签、资源id、资源别名</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// <p>项目ID，用作筛选</p>
	ProjectIds []*uint64 `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>费用归集类型，枚举值如下：<br>0 - 分摊<br>1 - 归集<br>-1 -  未分配</p>
	AllocationType []*int64 `json:"AllocationType,omitnil,omitempty" name:"AllocationType"`
}

func (r *DescribeAllocationSummaryByResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationSummaryByResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Month")
	delete(f, "PeriodType")
	delete(f, "TreeNodeUniqKeys")
	delete(f, "Sort")
	delete(f, "SortType")
	delete(f, "BillDates")
	delete(f, "BusinessCodes")
	delete(f, "OwnerUins")
	delete(f, "OperateUins")
	delete(f, "PayModes")
	delete(f, "ActionTypes")
	delete(f, "ProductCodes")
	delete(f, "RegionIds")
	delete(f, "ZoneIds")
	delete(f, "InstanceTypes")
	delete(f, "Tag")
	delete(f, "SearchKey")
	delete(f, "ProjectIds")
	delete(f, "AllocationType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllocationSummaryByResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationSummaryByResourceResponseParams struct {
	// <p>总条数</p>
	RecordNum *uint64 `json:"RecordNum,omitnil,omitempty" name:"RecordNum"`

	// <p>分账账单概览金额汇总</p>
	Total *AllocationOverviewTotal `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>分账账单按资源汇总明细</p>
	Detail []*AllocationSummaryByResource `json:"Detail,omitnil,omitempty" name:"Detail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllocationSummaryByResourceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllocationSummaryByResourceResponseParams `json:"Response"`
}

func (r *DescribeAllocationSummaryByResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationSummaryByResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationTreeRequestParams struct {
	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type DescribeAllocationTreeRequest struct {
	*tchttp.BaseRequest
	
	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *DescribeAllocationTreeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationTreeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllocationTreeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationTreeResponseParams struct {
	// <p>分账单元ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>分账单元名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分账单元唯一标识</p>
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// <p>子树</p>
	Children []*AllocationTree `json:"Children,omitnil,omitempty" name:"Children"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllocationTreeResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllocationTreeResponseParams `json:"Response"`
}

func (r *DescribeAllocationTreeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationTreeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationTrendByMonthRequestParams struct {
	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>分账单元唯一标识</p>
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// <p>产品编码，用作筛选</p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`
}

type DescribeAllocationTrendByMonthRequest struct {
	*tchttp.BaseRequest
	
	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>分账单元唯一标识</p>
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// <p>产品编码，用作筛选</p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`
}

func (r *DescribeAllocationTrendByMonthRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationTrendByMonthRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Month")
	delete(f, "TreeNodeUniqKey")
	delete(f, "BusinessCode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllocationTrendByMonthRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationTrendByMonthResponseParams struct {
	// <p>当月费用信息</p>
	Current *AllocationBillTrendDetail `json:"Current,omitnil,omitempty" name:"Current"`

	// <p>之前月份费用信息</p>
	Previous []*AllocationBillTrendDetail `json:"Previous,omitnil,omitempty" name:"Previous"`

	// <p>费用统计信息</p>
	Stat *AllocationStat `json:"Stat,omitnil,omitempty" name:"Stat"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllocationTrendByMonthResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllocationTrendByMonthResponseParams `json:"Response"`
}

func (r *DescribeAllocationTrendByMonthResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationTrendByMonthResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationUnitDetailRequestParams struct {
	// <p>所查询分账单元Id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type DescribeAllocationUnitDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>所查询分账单元Id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *DescribeAllocationUnitDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationUnitDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllocationUnitDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllocationUnitDetailResponseParams struct {
	// <p>分账单元ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>分账单元所属UIN</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>分账单元名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>分账单元父节点ID</p>
	ParentId *uint64 `json:"ParentId,omitnil,omitempty" name:"ParentId"`

	// <p>源组织名称</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>源组织ID</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>备注说明</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>分账单元标识</p>
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// <p>若分账单元设置归集规则，返回归集规则ID，若无分账规则，则不返回</p>
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllocationUnitDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllocationUnitDetailResponseParams `json:"Response"`
}

func (r *DescribeAllocationUnitDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllocationUnitDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillAdjustInfoRequestParams struct {
	// <p>格式：yyyy-MM<br>账单月份，month和timeFrom&amp;timeTo必传一个，如果有传timeFrom&amp;timeTo则month字段无效</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>格式：yyyy-MM-dd<br>开始时间，month和timeFrom&amp;timeTo必传一个，如果有该字段则month字段无效。timeFrom和timeTo必须一起传，且为相同月份，不支持跨月查询，查询结果是整月数据</p>
	TimeFrom *string `json:"TimeFrom,omitnil,omitempty" name:"TimeFrom"`

	// <p>格式：yyyy-MM-dd<br>截止时间，month和timeFrom&amp;timeTo必传一个，如果有该字段则month字段无效。timeFrom和timeTo必须一起传，且为相同月份，不支持跨月查询，查询结果是整月数据</p>
	TimeTo *string `json:"TimeTo,omitnil,omitempty" name:"TimeTo"`

	// <p>支付者的账号 ID（账号 ID 是用户在腾讯云的唯一账号标识），默认查询本账号账单，如集团管理账号需查询成员账号自付的账单，该字段需入参成员账号UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`
}

type DescribeBillAdjustInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>格式：yyyy-MM<br>账单月份，month和timeFrom&amp;timeTo必传一个，如果有传timeFrom&amp;timeTo则month字段无效</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>格式：yyyy-MM-dd<br>开始时间，month和timeFrom&amp;timeTo必传一个，如果有该字段则month字段无效。timeFrom和timeTo必须一起传，且为相同月份，不支持跨月查询，查询结果是整月数据</p>
	TimeFrom *string `json:"TimeFrom,omitnil,omitempty" name:"TimeFrom"`

	// <p>格式：yyyy-MM-dd<br>截止时间，month和timeFrom&amp;timeTo必传一个，如果有该字段则month字段无效。timeFrom和timeTo必须一起传，且为相同月份，不支持跨月查询，查询结果是整月数据</p>
	TimeTo *string `json:"TimeTo,omitnil,omitempty" name:"TimeTo"`

	// <p>支付者的账号 ID（账号 ID 是用户在腾讯云的唯一账号标识），默认查询本账号账单，如集团管理账号需查询成员账号自付的账单，该字段需入参成员账号UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`
}

func (r *DescribeBillAdjustInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillAdjustInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Month")
	delete(f, "TimeFrom")
	delete(f, "TimeTo")
	delete(f, "PayerUin")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillAdjustInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillAdjustInfoResponseParams struct {
	// <p>数据总量</p>
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>明细数据</p>
	Data []*AdjustInfoDetail `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillAdjustInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillAdjustInfoResponseParams `json:"Response"`
}

func (r *DescribeBillAdjustInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillAdjustInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillDetailForOrganizationRequestParams struct {
	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，依次类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数量，最大值为100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>周期类型，byUsedTime按计费周期/byPayTime按扣费周期。需要与费用中心该月份账单的周期保持一致。您可前往<a href="https://console.cloud.tencent.com/expense/bill/overview">账单概览</a>页面顶部查看确认您的账单统计周期类型。</p>
	//
	// Deprecated: PeriodType is deprecated.
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>月份，格式为yyyy-mm，Month和BeginTime&amp;EndTime必传一个，如果有传BeginTime&amp;EndTime则Month字段无效。最多可拉取近18个月内的数据。</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>周期开始时间，格式为yyyy-mm-dd hh:ii:ss，Month和BeginTime&amp;EndTime必传一个，如果有该字段则Month字段无效。BeginTime和EndTime必须一起传，且为相同月份，不支持跨月查询，查询结果是整月数据。最多可拉取18个月内的数据。</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>周期结束时间，格式为yyyy-mm-dd hh:ii:ss，Month和BeginTime&amp;EndTime必传一个，如果有该字段则Month字段无效。BeginTime和EndTime必须一起传，且为相同月份，不支持跨月查询，查询结果是整月数据。最多可拉取近18个月内的数据。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>是否需要访问列表的总记录数，用于前端分页<br>1-表示需要， 0-表示不需要</p>
	NeedRecordNum *int64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`

	// <p>付费模式 prePay(表示包年包月)/postPay(表示按时按量)</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>查询指定资源信息</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>查询交易类型（请使用交易类型名称入参），入参示例枚举如下：<br>包年包月新购<br>包年包月续费<br>包年包月配置变更<br>包年包月退款<br>按量计费扣费<br>线下项目扣费<br>线下产品扣费<br>调账扣费<br>调账补偿<br>按量计费小时结<br>按量计费日结<br>按量计费月结<br>竞价实例小时结<br>线下项目调账补偿<br>线下产品调账补偿<br>优惠扣费<br>优惠补偿<br>按量计费迁入资源<br>按量计费迁出资源<br>包年包月迁入资源<br>包年包月迁出资源<br>预付费用<br>小时费用<br>预留实例退款<br>按量计费冲正<br>包年包月转按量<br>保底扣款<br>节省计划小时费用</p>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>项目ID:资源所属项目ID</p>
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>产品名称代码<br>备注：如需获取当月使用过的BusinessCode，请调用API：<a href="https://cloud.tencent.com/document/product/555/35761">获取产品汇总费用分布</a></p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>上一次请求返回的上下文信息，翻页查询Month&gt;=2023-05的月份的数据可加快查询速度，数据量10万级别以上的用户建议使用，查询速度可提升2~10倍</p>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`
}

type DescribeBillDetailForOrganizationRequest struct {
	*tchttp.BaseRequest
	
	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，依次类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数量，最大值为100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>周期类型，byUsedTime按计费周期/byPayTime按扣费周期。需要与费用中心该月份账单的周期保持一致。您可前往<a href="https://console.cloud.tencent.com/expense/bill/overview">账单概览</a>页面顶部查看确认您的账单统计周期类型。</p>
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>月份，格式为yyyy-mm，Month和BeginTime&amp;EndTime必传一个，如果有传BeginTime&amp;EndTime则Month字段无效。最多可拉取近18个月内的数据。</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>周期开始时间，格式为yyyy-mm-dd hh:ii:ss，Month和BeginTime&amp;EndTime必传一个，如果有该字段则Month字段无效。BeginTime和EndTime必须一起传，且为相同月份，不支持跨月查询，查询结果是整月数据。最多可拉取18个月内的数据。</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>周期结束时间，格式为yyyy-mm-dd hh:ii:ss，Month和BeginTime&amp;EndTime必传一个，如果有该字段则Month字段无效。BeginTime和EndTime必须一起传，且为相同月份，不支持跨月查询，查询结果是整月数据。最多可拉取近18个月内的数据。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>是否需要访问列表的总记录数，用于前端分页<br>1-表示需要， 0-表示不需要</p>
	NeedRecordNum *int64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`

	// <p>付费模式 prePay(表示包年包月)/postPay(表示按时按量)</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>查询指定资源信息</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>查询交易类型（请使用交易类型名称入参），入参示例枚举如下：<br>包年包月新购<br>包年包月续费<br>包年包月配置变更<br>包年包月退款<br>按量计费扣费<br>线下项目扣费<br>线下产品扣费<br>调账扣费<br>调账补偿<br>按量计费小时结<br>按量计费日结<br>按量计费月结<br>竞价实例小时结<br>线下项目调账补偿<br>线下产品调账补偿<br>优惠扣费<br>优惠补偿<br>按量计费迁入资源<br>按量计费迁出资源<br>包年包月迁入资源<br>包年包月迁出资源<br>预付费用<br>小时费用<br>预留实例退款<br>按量计费冲正<br>包年包月转按量<br>保底扣款<br>节省计划小时费用</p>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>项目ID:资源所属项目ID</p>
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>产品名称代码<br>备注：如需获取当月使用过的BusinessCode，请调用API：<a href="https://cloud.tencent.com/document/product/555/35761">获取产品汇总费用分布</a></p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>上一次请求返回的上下文信息，翻页查询Month&gt;=2023-05的月份的数据可加快查询速度，数据量10万级别以上的用户建议使用，查询速度可提升2~10倍</p>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`
}

func (r *DescribeBillDetailForOrganizationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillDetailForOrganizationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PeriodType")
	delete(f, "Month")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "NeedRecordNum")
	delete(f, "PayMode")
	delete(f, "ResourceId")
	delete(f, "ActionType")
	delete(f, "ProjectId")
	delete(f, "BusinessCode")
	delete(f, "Context")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillDetailForOrganizationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillDetailForOrganizationResponseParams struct {
	// <p>详情列表</p>
	DetailSet []*DistributionBillDetail `json:"DetailSet,omitnil,omitempty" name:"DetailSet"`

	// <p>总记录数，24小时缓存一次，可能比实际总记录数少</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>本次请求的上下文信息，可用于下一次请求的请求参数中，加快查询速度</p>
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillDetailForOrganizationResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillDetailForOrganizationResponseParams `json:"Response"`
}

func (r *DescribeBillDetailForOrganizationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillDetailForOrganizationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillDetailRequestParams struct {
	// 分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，依次类推
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 数量，最大值为300
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 周期类型，byUsedTime按计费周期/byPayTime按扣费周期。需要与费用中心该月份账单的周期保持一致。您可前往[账单概览](https://console.cloud.tencent.com/expense/bill/overview)页面顶部查看确认您的账单统计周期类型。
	//
	// Deprecated: PeriodType is deprecated.
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// 月份，格式为yyyy-mm，Month和BeginTime&EndTime必传一个，如果有传BeginTime&EndTime则Month字段无效。最多可拉取近18个月内的数据。
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// 周期开始时间，格式为yyyy-mm-dd hh:ii:ss，Month和BeginTime&EndTime必传一个，如果有该字段则Month字段无效。BeginTime和EndTime必须一起传，且为相同月份，不支持跨月查询，查询结果是整月数据。最多可拉取18个月内的数据。
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 周期结束时间，格式为yyyy-mm-dd hh:ii:ss，Month和BeginTime&EndTime必传一个，如果有该字段则Month字段无效。BeginTime和EndTime必须一起传，且为相同月份，不支持跨月查询，查询结果是整月数据。最多可拉取近18个月内的数据。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 是否需要访问列表的总记录数，用于前端分页
	// 1-表示需要， 0-表示不需要
	NeedRecordNum *int64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`

	// 已废弃参数，未开放
	//
	// Deprecated: ProductCode is deprecated.
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 付费模式 prePay(表示包年包月)/postPay(表示按时按量)
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 查询指定资源信息
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 查询交易类型（请使用交易类型名称入参），入参示例枚举如下：
	// 包年包月新购
	// 包年包月续费
	// 包年包月配置变更
	// 包年包月退款 
	// 按量计费扣费 
	// 线下项目扣费 
	// 线下产品扣费 
	// 调账扣费 
	// 调账补偿 
	// 按量计费小时结 
	// 按量计费日结 
	// 按量计费月结 
	// 竞价实例小时结 
	// 线下项目调账补偿 
	// 线下产品调账补偿 
	// 优惠扣费 
	// 优惠补偿 
	// 按量计费迁入资源 
	// 按量计费迁出资源 
	// 包年包月迁入资源 
	// 包年包月迁出资源 
	// 预付费用 
	// 小时费用 
	// 预留实例退款 
	// 按量计费冲正 
	// 包年包月转按量 
	// 保底扣款 
	// 节省计划小时费用
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 项目ID:资源所属项目ID
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 产品名称代码
	// 备注：如需获取当月使用过的BusinessCode，请调用API：<a href="https://cloud.tencent.com/document/product/555/35761">获取产品汇总费用分布</a>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// 上一次请求返回的上下文信息，翻页查询Month>=2023-05的月份的数据可加快查询速度，数据量10万级别以上的用户建议使用，查询速度可提升2~10倍
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// 支付者的账号 ID（账号 ID 是用户在腾讯云的唯一账号标识），默认查询本账号账单，如集团管理账号需查询成员账号自付的账单，该字段需入参成员账号UIN
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`
}

type DescribeBillDetailRequest struct {
	*tchttp.BaseRequest
	
	// 分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，依次类推
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 数量，最大值为300
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 周期类型，byUsedTime按计费周期/byPayTime按扣费周期。需要与费用中心该月份账单的周期保持一致。您可前往[账单概览](https://console.cloud.tencent.com/expense/bill/overview)页面顶部查看确认您的账单统计周期类型。
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// 月份，格式为yyyy-mm，Month和BeginTime&EndTime必传一个，如果有传BeginTime&EndTime则Month字段无效。最多可拉取近18个月内的数据。
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// 周期开始时间，格式为yyyy-mm-dd hh:ii:ss，Month和BeginTime&EndTime必传一个，如果有该字段则Month字段无效。BeginTime和EndTime必须一起传，且为相同月份，不支持跨月查询，查询结果是整月数据。最多可拉取18个月内的数据。
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 周期结束时间，格式为yyyy-mm-dd hh:ii:ss，Month和BeginTime&EndTime必传一个，如果有该字段则Month字段无效。BeginTime和EndTime必须一起传，且为相同月份，不支持跨月查询，查询结果是整月数据。最多可拉取近18个月内的数据。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 是否需要访问列表的总记录数，用于前端分页
	// 1-表示需要， 0-表示不需要
	NeedRecordNum *int64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`

	// 已废弃参数，未开放
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 付费模式 prePay(表示包年包月)/postPay(表示按时按量)
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 查询指定资源信息
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 查询交易类型（请使用交易类型名称入参），入参示例枚举如下：
	// 包年包月新购
	// 包年包月续费
	// 包年包月配置变更
	// 包年包月退款 
	// 按量计费扣费 
	// 线下项目扣费 
	// 线下产品扣费 
	// 调账扣费 
	// 调账补偿 
	// 按量计费小时结 
	// 按量计费日结 
	// 按量计费月结 
	// 竞价实例小时结 
	// 线下项目调账补偿 
	// 线下产品调账补偿 
	// 优惠扣费 
	// 优惠补偿 
	// 按量计费迁入资源 
	// 按量计费迁出资源 
	// 包年包月迁入资源 
	// 包年包月迁出资源 
	// 预付费用 
	// 小时费用 
	// 预留实例退款 
	// 按量计费冲正 
	// 包年包月转按量 
	// 保底扣款 
	// 节省计划小时费用
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 项目ID:资源所属项目ID
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 产品名称代码
	// 备注：如需获取当月使用过的BusinessCode，请调用API：<a href="https://cloud.tencent.com/document/product/555/35761">获取产品汇总费用分布</a>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// 上一次请求返回的上下文信息，翻页查询Month>=2023-05的月份的数据可加快查询速度，数据量10万级别以上的用户建议使用，查询速度可提升2~10倍
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// 支付者的账号 ID（账号 ID 是用户在腾讯云的唯一账号标识），默认查询本账号账单，如集团管理账号需查询成员账号自付的账单，该字段需入参成员账号UIN
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`
}

func (r *DescribeBillDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PeriodType")
	delete(f, "Month")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "NeedRecordNum")
	delete(f, "ProductCode")
	delete(f, "PayMode")
	delete(f, "ResourceId")
	delete(f, "ActionType")
	delete(f, "ProjectId")
	delete(f, "BusinessCode")
	delete(f, "Context")
	delete(f, "PayerUin")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillDetailResponseParams struct {
	// 详情列表
	DetailSet []*BillDetail `json:"DetailSet,omitnil,omitempty" name:"DetailSet"`

	// 总记录数，24小时缓存一次，可能比实际总记录数少
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 本次请求的上下文信息，可用于下一次请求的请求参数中，加快查询速度
	Context *string `json:"Context,omitnil,omitempty" name:"Context"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillDetailResponseParams `json:"Response"`
}

func (r *DescribeBillDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillDownloadUrlRequestParams struct {
	// <p>账单类型，枚举值<br>billOverview=L0-PDF账单<br>billSummary=L1-汇总账单<br>billResource=L2-资源账单<br>billDetail=L3-明细账单<br>billPack=账单包</p>
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`

	// <p>月份，格式为yyyy-mm，不能早于2021-01  示例值：2026-11</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>下载的账号 ID列表，默认查询本账号账单，如集团管理账号需下载成员账号自付的账单，该字段需入参成员账号UIN</p>
	ChildUin []*string `json:"ChildUin,omitnil,omitempty" name:"ChildUin"`
}

type DescribeBillDownloadUrlRequest struct {
	*tchttp.BaseRequest
	
	// <p>账单类型，枚举值<br>billOverview=L0-PDF账单<br>billSummary=L1-汇总账单<br>billResource=L2-资源账单<br>billDetail=L3-明细账单<br>billPack=账单包</p>
	FileType *string `json:"FileType,omitnil,omitempty" name:"FileType"`

	// <p>月份，格式为yyyy-mm，不能早于2021-01  示例值：2026-11</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>下载的账号 ID列表，默认查询本账号账单，如集团管理账号需下载成员账号自付的账单，该字段需入参成员账号UIN</p>
	ChildUin []*string `json:"ChildUin,omitnil,omitempty" name:"ChildUin"`
}

func (r *DescribeBillDownloadUrlRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillDownloadUrlRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "FileType")
	delete(f, "Month")
	delete(f, "ChildUin")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillDownloadUrlRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillDownloadUrlResponseParams struct {
	// <p>账单文件是否准备就绪，0文件生成中，1文件已生成</p>
	Ready *int64 `json:"Ready,omitnil,omitempty" name:"Ready"`

	// <p>账单文件下载链接，有效时长为一天</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DownloadUrl *string `json:"DownloadUrl,omitnil,omitempty" name:"DownloadUrl"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillDownloadUrlResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillDownloadUrlResponseParams `json:"Response"`
}

func (r *DescribeBillDownloadUrlResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillDownloadUrlResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillListRequestParams struct {
	// 查询范围的起始时间（包含）时间格式 yyyy-MM-dd HH:mm:ss 开始时间和结束时间差值小于等于六个月
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 查询范围的结束时间（包含）时间格式 yyyy-MM-dd HH:mm:ss ，开始时间和结束时间差值小于等于六个月
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 翻页偏移量，初始值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页的限制数量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 交易类型： all所有交易类型，recharge充值，return退款，unblock解冻，agentin资金转入，advanced垫付，cash提现，deduct扣费，block冻结，agentout资金转出，repay垫付回款，repayment还款(仅国际信用账户)，adj_refund调增(仅国际信用账户)，adj_deduct调减(仅国际信用账户)
	PayType []*string `json:"PayType,omitnil,omitempty" name:"PayType"`

	// 扣费模式，
	// 当所选的交易类型为扣费deduct时： 
	// all所有扣费类型;trade预付费支付;hour_h按量小时结;hour_d按量日结;hour_m按量月结;decompensate调账扣费;other第三方扣费;panshi 线下项目扣费;offline 线下产品扣费;
	// 
	// 当所选的交易类型为扣费recharge时： 
	// online 在线充值;bank-enterprice 银企直联;offline 线下充值;transfer 分成充值
	// 
	// 当所选的交易类型为扣费cash时： 
	// online 线上提现;offline 线下提现;panshi 赠送金清零
	// 
	// 当所选的交易类型为扣费advanced时： 
	// advanced 垫付充值
	// 
	// 当所选的交易类型为扣费repay时： 
	// panshi 垫付回款
	// 
	// 当所选的交易类型为扣费block时： 
	// other 第三方冻结;hour 按量冻结;month按月冻结
	// 
	// 当所选的交易类型为扣费return时： 
	// compensate 调账补偿;trade 预付费退款
	// 
	// 当所选的交易类型为扣费unblock时：
	// other 第三方解冻;hour 按量解冻;month 按月解冻
	SubPayType []*string `json:"SubPayType,omitnil,omitempty" name:"SubPayType"`

	// 是否返回0元交易金额的交易项，取值：0-不返回，1-返回。不传该参数则不返回
	WithZeroAmount *uint64 `json:"WithZeroAmount,omitnil,omitempty" name:"WithZeroAmount"`
}

type DescribeBillListRequest struct {
	*tchttp.BaseRequest
	
	// 查询范围的起始时间（包含）时间格式 yyyy-MM-dd HH:mm:ss 开始时间和结束时间差值小于等于六个月
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 查询范围的结束时间（包含）时间格式 yyyy-MM-dd HH:mm:ss ，开始时间和结束时间差值小于等于六个月
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 翻页偏移量，初始值为0
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 每页的限制数量
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 交易类型： all所有交易类型，recharge充值，return退款，unblock解冻，agentin资金转入，advanced垫付，cash提现，deduct扣费，block冻结，agentout资金转出，repay垫付回款，repayment还款(仅国际信用账户)，adj_refund调增(仅国际信用账户)，adj_deduct调减(仅国际信用账户)
	PayType []*string `json:"PayType,omitnil,omitempty" name:"PayType"`

	// 扣费模式，
	// 当所选的交易类型为扣费deduct时： 
	// all所有扣费类型;trade预付费支付;hour_h按量小时结;hour_d按量日结;hour_m按量月结;decompensate调账扣费;other第三方扣费;panshi 线下项目扣费;offline 线下产品扣费;
	// 
	// 当所选的交易类型为扣费recharge时： 
	// online 在线充值;bank-enterprice 银企直联;offline 线下充值;transfer 分成充值
	// 
	// 当所选的交易类型为扣费cash时： 
	// online 线上提现;offline 线下提现;panshi 赠送金清零
	// 
	// 当所选的交易类型为扣费advanced时： 
	// advanced 垫付充值
	// 
	// 当所选的交易类型为扣费repay时： 
	// panshi 垫付回款
	// 
	// 当所选的交易类型为扣费block时： 
	// other 第三方冻结;hour 按量冻结;month按月冻结
	// 
	// 当所选的交易类型为扣费return时： 
	// compensate 调账补偿;trade 预付费退款
	// 
	// 当所选的交易类型为扣费unblock时：
	// other 第三方解冻;hour 按量解冻;month 按月解冻
	SubPayType []*string `json:"SubPayType,omitnil,omitempty" name:"SubPayType"`

	// 是否返回0元交易金额的交易项，取值：0-不返回，1-返回。不传该参数则不返回
	WithZeroAmount *uint64 `json:"WithZeroAmount,omitnil,omitempty" name:"WithZeroAmount"`
}

func (r *DescribeBillListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "PayType")
	delete(f, "SubPayType")
	delete(f, "WithZeroAmount")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillListResponseParams struct {
	// 收支明细列表
	TransactionList []*BillTransactionInfo `json:"TransactionList,omitnil,omitempty" name:"TransactionList"`

	// 总条数
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 退费总额，单位（分）
	ReturnAmount *float64 `json:"ReturnAmount,omitnil,omitempty" name:"ReturnAmount"`

	// 充值总额，单位（分）
	RechargeAmount *float64 `json:"RechargeAmount,omitnil,omitempty" name:"RechargeAmount"`

	// 冻结总额，单位（分）
	BlockAmount *float64 `json:"BlockAmount,omitnil,omitempty" name:"BlockAmount"`

	// 解冻总额，单位（分）
	UnblockAmount *float64 `json:"UnblockAmount,omitnil,omitempty" name:"UnblockAmount"`

	// 扣费总额，单位（分）
	DeductAmount *float64 `json:"DeductAmount,omitnil,omitempty" name:"DeductAmount"`

	// 资金转入总额，单位（分）
	AgentInAmount *float64 `json:"AgentInAmount,omitnil,omitempty" name:"AgentInAmount"`

	// 垫付充值总额，单位（分）
	AdvanceRechargeAmount *float64 `json:"AdvanceRechargeAmount,omitnil,omitempty" name:"AdvanceRechargeAmount"`

	// 提现扣减总额，单位（分）
	WithdrawAmount *float64 `json:"WithdrawAmount,omitnil,omitempty" name:"WithdrawAmount"`

	// 资金转出总额，单位（分）
	AgentOutAmount *float64 `json:"AgentOutAmount,omitnil,omitempty" name:"AgentOutAmount"`

	// 还垫付总额，单位（分）
	AdvancePayAmount *float64 `json:"AdvancePayAmount,omitnil,omitempty" name:"AdvancePayAmount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillListResponseParams `json:"Response"`
}

func (r *DescribeBillListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillResourceSummaryForOrganizationRequestParams struct {
	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，依次类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>月份，格式为yyyy-mm。不能早于开通账单2.0的月份</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>周期类型，byUsedTime按计费周期/byPayTime按扣费周期。需要与费用中心该月份账单的周期保持一致。您可前往<a href="https://console.cloud.tencent.com/expense/bill/overview">账单概览</a>页面顶部查看确认您的账单统计周期类型。</p>
	//
	// Deprecated: PeriodType is deprecated.
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>是否需要访问列表的总记录数，用于前端分页<br>1-表示需要， 0-表示不需要</p>
	NeedRecordNum *int64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`

	// <p>查询交易类型（请使用交易类型名称入参），入参示例枚举如下：<br>包年包月新购<br>包年包月续费<br>包年包月配置变更<br>包年包月退款<br>按量计费扣费<br>线下项目扣费<br>线下产品扣费<br>调账扣费<br>调账补偿<br>按量计费小时结<br>按量计费日结<br>按量计费月结<br>竞价实例小时结<br>线下项目调账补偿<br>线下产品调账补偿<br>优惠扣费<br>优惠补偿<br>按量计费迁入资源<br>按量计费迁出资源<br>包年包月迁入资源<br>包年包月迁出资源<br>预付费用<br>小时费用<br>预留实例退款<br>按量计费冲正<br>包年包月转按量<br>保底扣款<br>节省计划小时费用</p>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>查询指定资源信息</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>付费模式 prePay/postPay</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>产品名称代码<br>备注：如需获取当月使用过的BusinessCode，请调用API：<a href="https://cloud.tencent.com/document/product/555/35761">获取产品汇总费用分布</a></p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>分账标签键，用户自定义（支持2021-01以后账单查询）</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>分账标签值，该参数为空表示该标签键下未设置标签值的记录<br>（支持2021-01以后账单查询）</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type DescribeBillResourceSummaryForOrganizationRequest struct {
	*tchttp.BaseRequest
	
	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，依次类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>月份，格式为yyyy-mm。不能早于开通账单2.0的月份</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>周期类型，byUsedTime按计费周期/byPayTime按扣费周期。需要与费用中心该月份账单的周期保持一致。您可前往<a href="https://console.cloud.tencent.com/expense/bill/overview">账单概览</a>页面顶部查看确认您的账单统计周期类型。</p>
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>是否需要访问列表的总记录数，用于前端分页<br>1-表示需要， 0-表示不需要</p>
	NeedRecordNum *int64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`

	// <p>查询交易类型（请使用交易类型名称入参），入参示例枚举如下：<br>包年包月新购<br>包年包月续费<br>包年包月配置变更<br>包年包月退款<br>按量计费扣费<br>线下项目扣费<br>线下产品扣费<br>调账扣费<br>调账补偿<br>按量计费小时结<br>按量计费日结<br>按量计费月结<br>竞价实例小时结<br>线下项目调账补偿<br>线下产品调账补偿<br>优惠扣费<br>优惠补偿<br>按量计费迁入资源<br>按量计费迁出资源<br>包年包月迁入资源<br>包年包月迁出资源<br>预付费用<br>小时费用<br>预留实例退款<br>按量计费冲正<br>包年包月转按量<br>保底扣款<br>节省计划小时费用</p>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>查询指定资源信息</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>付费模式 prePay/postPay</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>产品名称代码<br>备注：如需获取当月使用过的BusinessCode，请调用API：<a href="https://cloud.tencent.com/document/product/555/35761">获取产品汇总费用分布</a></p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>分账标签键，用户自定义（支持2021-01以后账单查询）</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>分账标签值，该参数为空表示该标签键下未设置标签值的记录<br>（支持2021-01以后账单查询）</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

func (r *DescribeBillResourceSummaryForOrganizationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillResourceSummaryForOrganizationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Month")
	delete(f, "PeriodType")
	delete(f, "NeedRecordNum")
	delete(f, "ActionType")
	delete(f, "ResourceId")
	delete(f, "PayMode")
	delete(f, "BusinessCode")
	delete(f, "TagKey")
	delete(f, "TagValue")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillResourceSummaryForOrganizationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillResourceSummaryForOrganizationResponseParams struct {
	// <p>资源汇总列表</p>
	ResourceSummarySet []*BillDistributionResourceSummary `json:"ResourceSummarySet,omitnil,omitempty" name:"ResourceSummarySet"`

	// <p>资源汇总列表总数，入参NeedRecordNum为0时不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillResourceSummaryForOrganizationResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillResourceSummaryForOrganizationResponseParams `json:"Response"`
}

func (r *DescribeBillResourceSummaryForOrganizationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillResourceSummaryForOrganizationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillResourceSummaryRequestParams struct {
	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，依次类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>月份，格式为yyyy-mm，不能早于2021-01  示例值：2026-11</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>周期类型，byUsedTime按计费周期/byPayTime按扣费周期。需要与费用中心该月份账单的周期保持一致。您可前往<a href="https://console.cloud.tencent.com/expense/bill/overview">账单概览</a>页面顶部查看确认您的账单统计周期类型。</p>
	//
	// Deprecated: PeriodType is deprecated.
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>是否需要访问列表的总记录数，用于前端分页<br>1-表示需要， 0-表示不需要</p>
	NeedRecordNum *int64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`

	// <p>查询交易类型（请使用交易类型名称入参），入参示例枚举如下：<br>包年包月新购<br>包年包月续费<br>包年包月配置变更<br>包年包月退款<br>按量计费扣费<br>线下项目扣费<br>线下产品扣费<br>调账扣费<br>调账补偿<br>按量计费小时结<br>按量计费日结<br>按量计费月结<br>竞价实例小时结<br>线下项目调账补偿<br>线下产品调账补偿<br>优惠扣费<br>优惠补偿<br>按量计费迁入资源<br>按量计费迁出资源<br>包年包月迁入资源<br>包年包月迁出资源<br>预付费用<br>小时费用<br>预留实例退款<br>按量计费冲正<br>包年包月转按量<br>保底扣款<br>节省计划小时费用</p>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>查询指定资源信息</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>付费模式 prePay/postPay</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>产品名称代码<br>备注：如需获取当月使用过的BusinessCode，请调用API：<a href="https://cloud.tencent.com/document/product/555/35761">获取产品汇总费用分布</a></p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>支付者的账号 ID（账号 ID 是用户在腾讯云的唯一账号标识），默认查询本账号账单，如集团管理账号需查询成员账号自付的账单，该字段需入参成员账号UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// <p>分账标签键，用户自定义（支持2021-01以后账单查询）</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>分账标签值，该参数为空表示该标签键下未设置标签值的记录<br>（支持2021-01以后账单查询）</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type DescribeBillResourceSummaryRequest struct {
	*tchttp.BaseRequest
	
	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，依次类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>月份，格式为yyyy-mm，不能早于2021-01  示例值：2026-11</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>周期类型，byUsedTime按计费周期/byPayTime按扣费周期。需要与费用中心该月份账单的周期保持一致。您可前往<a href="https://console.cloud.tencent.com/expense/bill/overview">账单概览</a>页面顶部查看确认您的账单统计周期类型。</p>
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>是否需要访问列表的总记录数，用于前端分页<br>1-表示需要， 0-表示不需要</p>
	NeedRecordNum *int64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`

	// <p>查询交易类型（请使用交易类型名称入参），入参示例枚举如下：<br>包年包月新购<br>包年包月续费<br>包年包月配置变更<br>包年包月退款<br>按量计费扣费<br>线下项目扣费<br>线下产品扣费<br>调账扣费<br>调账补偿<br>按量计费小时结<br>按量计费日结<br>按量计费月结<br>竞价实例小时结<br>线下项目调账补偿<br>线下产品调账补偿<br>优惠扣费<br>优惠补偿<br>按量计费迁入资源<br>按量计费迁出资源<br>包年包月迁入资源<br>包年包月迁出资源<br>预付费用<br>小时费用<br>预留实例退款<br>按量计费冲正<br>包年包月转按量<br>保底扣款<br>节省计划小时费用</p>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>查询指定资源信息</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>付费模式 prePay/postPay</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>产品名称代码<br>备注：如需获取当月使用过的BusinessCode，请调用API：<a href="https://cloud.tencent.com/document/product/555/35761">获取产品汇总费用分布</a></p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>支付者的账号 ID（账号 ID 是用户在腾讯云的唯一账号标识），默认查询本账号账单，如集团管理账号需查询成员账号自付的账单，该字段需入参成员账号UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// <p>分账标签键，用户自定义（支持2021-01以后账单查询）</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>分账标签值，该参数为空表示该标签键下未设置标签值的记录<br>（支持2021-01以后账单查询）</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

func (r *DescribeBillResourceSummaryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillResourceSummaryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Month")
	delete(f, "PeriodType")
	delete(f, "NeedRecordNum")
	delete(f, "ActionType")
	delete(f, "ResourceId")
	delete(f, "PayMode")
	delete(f, "BusinessCode")
	delete(f, "PayerUin")
	delete(f, "TagKey")
	delete(f, "TagValue")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillResourceSummaryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillResourceSummaryResponseParams struct {
	// <p>资源汇总列表</p>
	ResourceSummarySet []*BillResourceSummary `json:"ResourceSummarySet,omitnil,omitempty" name:"ResourceSummarySet"`

	// <p>资源汇总列表总数，入参NeedRecordNum为0时不返回</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillResourceSummaryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillResourceSummaryResponseParams `json:"Response"`
}

func (r *DescribeBillResourceSummaryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillResourceSummaryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillSummaryByPayModeRequestParams struct {
	// <p>目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>查询账单数据的用户UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`
}

type DescribeBillSummaryByPayModeRequest struct {
	*tchttp.BaseRequest
	
	// <p>目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>查询账单数据的用户UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`
}

func (r *DescribeBillSummaryByPayModeRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillSummaryByPayModeRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "PayerUin")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillSummaryByPayModeRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillSummaryByPayModeResponseParams struct {
	// <p>数据是否准备好，0准备中，1已就绪。（Ready=0，为当前UIN首次进行初始化出账，预计需要5~10分钟出账，请于10分钟后重试即可）</p>
	Ready *uint64 `json:"Ready,omitnil,omitempty" name:"Ready"`

	// <p>各付费模式花费分布详情</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SummaryOverview []*PayModeSummaryOverviewItem `json:"SummaryOverview,omitnil,omitempty" name:"SummaryOverview"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillSummaryByPayModeResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillSummaryByPayModeResponseParams `json:"Response"`
}

func (r *DescribeBillSummaryByPayModeResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillSummaryByPayModeResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillSummaryByProductRequestParams struct {
	// <p>目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>查询账单数据的用户UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// <p>款项类别，与L0账单上的汇总类别对应。 此参数自账单3.0（即2021-01）之后开始生效。</p><p>枚举值：</p><ul><li>consume： 消费</li><li>refund： 退款</li><li>adjustment： 调账</li></ul>
	PayType *string `json:"PayType,omitnil,omitempty" name:"PayType"`
}

type DescribeBillSummaryByProductRequest struct {
	*tchttp.BaseRequest
	
	// <p>目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>查询账单数据的用户UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// <p>款项类别，与L0账单上的汇总类别对应。 此参数自账单3.0（即2021-01）之后开始生效。</p><p>枚举值：</p><ul><li>consume： 消费</li><li>refund： 退款</li><li>adjustment： 调账</li></ul>
	PayType *string `json:"PayType,omitnil,omitempty" name:"PayType"`
}

func (r *DescribeBillSummaryByProductRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillSummaryByProductRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "PayerUin")
	delete(f, "PayType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillSummaryByProductRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillSummaryByProductResponseParams struct {
	// <p>数据是否准备好，0准备中，1已就绪。（Ready=0，为当前UIN首次进行初始化出账，预计需要5~10分钟出账，请于10分钟后重试即可）</p>
	Ready *uint64 `json:"Ready,omitnil,omitempty" name:"Ready"`

	// <p>总花费详情</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SummaryTotal *BusinessSummaryTotal `json:"SummaryTotal,omitnil,omitempty" name:"SummaryTotal"`

	// <p>各产品花费分布</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SummaryOverview []*BusinessSummaryOverviewItem `json:"SummaryOverview,omitnil,omitempty" name:"SummaryOverview"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillSummaryByProductResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillSummaryByProductResponseParams `json:"Response"`
}

func (r *DescribeBillSummaryByProductResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillSummaryByProductResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillSummaryByProjectRequestParams struct {
	// 目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 查询账单数据的用户UIN
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`
}

type DescribeBillSummaryByProjectRequest struct {
	*tchttp.BaseRequest
	
	// 目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 查询账单数据的用户UIN
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`
}

func (r *DescribeBillSummaryByProjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillSummaryByProjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "PayerUin")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillSummaryByProjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillSummaryByProjectResponseParams struct {
	// 数据是否准备好，0准备中，1已就绪。（Ready=0，为当前UIN首次进行初始化出账，预计需要5~10分钟出账，请于10分钟后重试即可）
	Ready *uint64 `json:"Ready,omitnil,omitempty" name:"Ready"`

	// 各项目花费分布详情
	// 注意：此字段可能返回 null，表示取不到有效值。
	SummaryOverview []*ProjectSummaryOverviewItem `json:"SummaryOverview,omitnil,omitempty" name:"SummaryOverview"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillSummaryByProjectResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillSummaryByProjectResponseParams `json:"Response"`
}

func (r *DescribeBillSummaryByProjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillSummaryByProjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillSummaryByRegionRequestParams struct {
	// <p>目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>查询账单数据的用户UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`
}

type DescribeBillSummaryByRegionRequest struct {
	*tchttp.BaseRequest
	
	// <p>目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>查询账单数据的用户UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`
}

func (r *DescribeBillSummaryByRegionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillSummaryByRegionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "PayerUin")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillSummaryByRegionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillSummaryByRegionResponseParams struct {
	// <p>数据是否准备好，0准备中，1已就绪。（Ready=0，为当前UIN首次进行初始化出账，预计需要5~10分钟出账，请于10分钟后重试即可）</p>
	Ready *uint64 `json:"Ready,omitnil,omitempty" name:"Ready"`

	// <p>各地域花费分布详情</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SummaryOverview []*RegionSummaryOverviewItem `json:"SummaryOverview,omitnil,omitempty" name:"SummaryOverview"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillSummaryByRegionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillSummaryByRegionResponseParams `json:"Response"`
}

func (r *DescribeBillSummaryByRegionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillSummaryByRegionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillSummaryByTagRequestParams struct {
	// <p>目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>分账标签键，用户自定义</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>查询账单数据的用户UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// <p>分账标签值</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type DescribeBillSummaryByTagRequest struct {
	*tchttp.BaseRequest
	
	// <p>目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2026-11，EndTime 为 2026-11，查询结果是 2026 年 11 月数据。格式为yyyy-mm，不能早于2021-01</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>分账标签键，用户自定义</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>查询账单数据的用户UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// <p>分账标签值</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

func (r *DescribeBillSummaryByTagRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillSummaryByTagRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "TagKey")
	delete(f, "PayerUin")
	delete(f, "TagValue")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillSummaryByTagRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillSummaryByTagResponseParams struct {
	// <p>数据是否准备好，0准备中，1已就绪。（Ready=0，为当前UIN首次进行初始化出账，预计需要5~10分钟出账，请于10分钟后重试即可）</p>
	Ready *uint64 `json:"Ready,omitnil,omitempty" name:"Ready"`

	// <p>各标签值花费分布详情</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SummaryOverview []*TagSummaryOverviewItem `json:"SummaryOverview,omitnil,omitempty" name:"SummaryOverview"`

	// <p>总数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SummaryTotal *SummaryTotal `json:"SummaryTotal,omitnil,omitempty" name:"SummaryTotal"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillSummaryByTagResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillSummaryByTagResponseParams `json:"Response"`
}

func (r *DescribeBillSummaryByTagResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillSummaryByTagResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillSummaryForOrganizationRequestParams struct {
	// <p>账单月份，格式为2023-04</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>账单维度类型，枚举值如下：business、project、region、payMode、tag</p>
	GroupType *string `json:"GroupType,omitnil,omitempty" name:"GroupType"`

	// <p>标签键，GroupType=tag获取标签维度账单时传</p>
	TagKey []*string `json:"TagKey,omitnil,omitempty" name:"TagKey"`
}

type DescribeBillSummaryForOrganizationRequest struct {
	*tchttp.BaseRequest
	
	// <p>账单月份，格式为2023-04</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>账单维度类型，枚举值如下：business、project、region、payMode、tag</p>
	GroupType *string `json:"GroupType,omitnil,omitempty" name:"GroupType"`

	// <p>标签键，GroupType=tag获取标签维度账单时传</p>
	TagKey []*string `json:"TagKey,omitnil,omitempty" name:"TagKey"`
}

func (r *DescribeBillSummaryForOrganizationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillSummaryForOrganizationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Month")
	delete(f, "GroupType")
	delete(f, "TagKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillSummaryForOrganizationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillSummaryForOrganizationResponseParams struct {
	// <p>数据是否准备好，0准备中，1已就绪。（Ready=0，为当前UIN首次进行初始化出账，预计需要5~10分钟出账，请于10分钟后重试即可）</p>
	Ready *uint64 `json:"Ready,omitnil,omitempty" name:"Ready"`

	// <p>账单多维度汇总消费详情</p>
	SummaryDetail []*SummaryDetail `json:"SummaryDetail,omitnil,omitempty" name:"SummaryDetail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillSummaryForOrganizationResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillSummaryForOrganizationResponseParams `json:"Response"`
}

func (r *DescribeBillSummaryForOrganizationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillSummaryForOrganizationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillSummaryRequestParams struct {
	// <p>月份，格式为yyyy-mm，不能早于2021-01  示例值：2026-11</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>账单维度类型，枚举值如下：business、project、region、payMode、tag</p>
	GroupType *string `json:"GroupType,omitnil,omitempty" name:"GroupType"`

	// <p>标签键，GroupType=tag获取标签维度账单时传</p>
	TagKey []*string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>操作者UIN：操作者账号 ID（预付费资源下单或后付费操作开通资源账号的 ID 或者角色 ID ）</p>
	OperateUin *string `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// <p>支付者的账号 ID（账号 ID 是用户在腾讯云的唯一账号标识），默认查询本账号账单，如集团管理账号需查询成员账号自付的账单，该字段需入参成员账号UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`
}

type DescribeBillSummaryRequest struct {
	*tchttp.BaseRequest
	
	// <p>月份，格式为yyyy-mm，不能早于2021-01  示例值：2026-11</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>账单维度类型，枚举值如下：business、project、region、payMode、tag</p>
	GroupType *string `json:"GroupType,omitnil,omitempty" name:"GroupType"`

	// <p>标签键，GroupType=tag获取标签维度账单时传</p>
	TagKey []*string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>操作者UIN：操作者账号 ID（预付费资源下单或后付费操作开通资源账号的 ID 或者角色 ID ）</p>
	OperateUin *string `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// <p>支付者的账号 ID（账号 ID 是用户在腾讯云的唯一账号标识），默认查询本账号账单，如集团管理账号需查询成员账号自付的账单，该字段需入参成员账号UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`
}

func (r *DescribeBillSummaryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillSummaryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Month")
	delete(f, "GroupType")
	delete(f, "TagKey")
	delete(f, "OperateUin")
	delete(f, "PayerUin")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBillSummaryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBillSummaryResponseParams struct {
	// <p>数据是否准备好，0准备中，1已就绪。（Ready=0，为当前UIN首次进行初始化出账，预计需要5~10分钟出账，请于10分钟后重试即可）</p>
	Ready *uint64 `json:"Ready,omitnil,omitempty" name:"Ready"`

	// <p>账单多维度汇总消费详情</p>
	SummaryDetail []*SummaryDetail `json:"SummaryDetail,omitnil,omitempty" name:"SummaryDetail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBillSummaryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBillSummaryResponseParams `json:"Response"`
}

func (r *DescribeBillSummaryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBillSummaryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBudgetOperationLogRequestParams struct {
	// 页码
	PageNo *int64 `json:"PageNo,omitnil,omitempty" name:"PageNo"`

	// 每页数目
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 预算项目id
	BudgetId *string `json:"BudgetId,omitnil,omitempty" name:"BudgetId"`
}

type DescribeBudgetOperationLogRequest struct {
	*tchttp.BaseRequest
	
	// 页码
	PageNo *int64 `json:"PageNo,omitnil,omitempty" name:"PageNo"`

	// 每页数目
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 预算项目id
	BudgetId *string `json:"BudgetId,omitnil,omitempty" name:"BudgetId"`
}

func (r *DescribeBudgetOperationLogRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBudgetOperationLogRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageNo")
	delete(f, "PageSize")
	delete(f, "BudgetId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBudgetOperationLogRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBudgetOperationLogResponseParams struct {
	// 预算修改记录详情
	Data *DataForBudgetOperationLogPage `json:"Data,omitnil,omitempty" name:"Data"`

	// 信息提示
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 返回码
	Code *int64 `json:"Code,omitnil,omitempty" name:"Code"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBudgetOperationLogResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBudgetOperationLogResponseParams `json:"Response"`
}

func (r *DescribeBudgetOperationLogResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBudgetOperationLogResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBudgetRemindRecordListRequestParams struct {
	// 页码，整型
	PageNo *int64 `json:"PageNo,omitnil,omitempty" name:"PageNo"`

	// 每页数目，整型
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 预算基础信息关联id
	BudgetId *string `json:"BudgetId,omitnil,omitempty" name:"BudgetId"`
}

type DescribeBudgetRemindRecordListRequest struct {
	*tchttp.BaseRequest
	
	// 页码，整型
	PageNo *int64 `json:"PageNo,omitnil,omitempty" name:"PageNo"`

	// 每页数目，整型
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 预算基础信息关联id
	BudgetId *string `json:"BudgetId,omitnil,omitempty" name:"BudgetId"`
}

func (r *DescribeBudgetRemindRecordListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBudgetRemindRecordListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageNo")
	delete(f, "PageSize")
	delete(f, "BudgetId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBudgetRemindRecordListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBudgetRemindRecordListResponseParams struct {
	// 预算配置属性
	Data *BudgetRemindRecordList `json:"Data,omitnil,omitempty" name:"Data"`

	// 错误信息提示
	// 注意：此字段可能返回 null，表示取不到有效值。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 错误响应码
	Code *int64 `json:"Code,omitnil,omitempty" name:"Code"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBudgetRemindRecordListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBudgetRemindRecordListResponseParams `json:"Response"`
}

func (r *DescribeBudgetRemindRecordListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBudgetRemindRecordListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBudgetRequestParams struct {
	// 页码，整型
	PageNo *int64 `json:"PageNo,omitnil,omitempty" name:"PageNo"`

	// 每页数目，整型
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 预算项目id
	BudgetId *string `json:"BudgetId,omitnil,omitempty" name:"BudgetId"`

	// 预算名称
	BudgetName *string `json:"BudgetName,omitnil,omitempty" name:"BudgetName"`

	// EXPIRED失效，ACTIVE生效中， ACTIVATED待生效
	BudgetStatus *string `json:"BudgetStatus,omitnil,omitempty" name:"BudgetStatus"`

	// DAY天 MONTH月度 QUARTER季度 YEAR年度
	CycleTypes []*string `json:"CycleTypes,omitnil,omitempty" name:"CycleTypes"`
}

type DescribeBudgetRequest struct {
	*tchttp.BaseRequest
	
	// 页码，整型
	PageNo *int64 `json:"PageNo,omitnil,omitempty" name:"PageNo"`

	// 每页数目，整型
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// 预算项目id
	BudgetId *string `json:"BudgetId,omitnil,omitempty" name:"BudgetId"`

	// 预算名称
	BudgetName *string `json:"BudgetName,omitnil,omitempty" name:"BudgetName"`

	// EXPIRED失效，ACTIVE生效中， ACTIVATED待生效
	BudgetStatus *string `json:"BudgetStatus,omitnil,omitempty" name:"BudgetStatus"`

	// DAY天 MONTH月度 QUARTER季度 YEAR年度
	CycleTypes []*string `json:"CycleTypes,omitnil,omitempty" name:"CycleTypes"`
}

func (r *DescribeBudgetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBudgetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageNo")
	delete(f, "PageSize")
	delete(f, "BudgetId")
	delete(f, "BudgetName")
	delete(f, "BudgetStatus")
	delete(f, "CycleTypes")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeBudgetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeBudgetResponseParams struct {
	// 预算项目详情
	Data *DataForBudgetInfoPage `json:"Data,omitnil,omitempty" name:"Data"`

	// 信息提示
	// 注意：此字段可能返回 null，表示取不到有效值。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 返回码
	Code *int64 `json:"Code,omitnil,omitempty" name:"Code"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeBudgetResponse struct {
	*tchttp.BaseResponse
	Response *DescribeBudgetResponseParams `json:"Response"`
}

func (r *DescribeBudgetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeBudgetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCostDetailRequestParams struct {
	// <p>数量，最大值为100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>周期开始时间，查询粒度为天级别，需传入时分秒参数，格式为yyyy-mm-dd hh:ii:ss，Month和BeginTime&amp;EndTime必传一个，如果有该字段则Month字段无效。BeginTime和EndTime必须一起传，且为同一月份，暂不支持跨月拉取。可拉取的数据是开通消耗账单后，且距今 18 个月内的数据。</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>周期结束时间，查询粒度为天级别，需传入时分秒参数，格式为yyyy-mm-dd hh:ii:ss，Month和BeginTime&amp;EndTime必传一个，如果有该字段则Month字段无效。BeginTime和EndTime必须一起传，且为同一月份，暂不支持跨月拉取。可拉取的数据是开通消耗账单后，且距今 18 个月内的数据。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>是否需要访问列表的总记录数，用于前端分页<br>1-表示需要， 0-表示不需要</p>
	NeedRecordNum *uint64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`

	// <p>月份，格式为yyyy-mm，Month和BeginTime&amp;EndTime必传一个，如果有传BeginTime&amp;EndTime则Month字段无效。不能早于开通消耗账单的月份，最多可拉取18个月内的数据。</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>查询指定产品信息</p>
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// <p>付费模式 prePay/postPay</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>资源ID，用于查询指定资源信息</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/555/41006">DescribeCostSummaryByResource</a></p><p>可通过 DescribeCostSummaryByResource 接口返回的 Data.ResourceId 获取，或在控制台资源页查看</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>产品名称代码</p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>项目ID:资源所属项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>地域ID</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/555/41007">DescribeCostSummaryByRegion</a></p><p>可通过 DescribeCostSummaryByRegion 接口返回的 Data.RegionId 获取，或在控制台地域列表查看</p>
	RegionId *string `json:"RegionId,omitnil,omitempty" name:"RegionId"`
}

type DescribeCostDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>数量，最大值为100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>周期开始时间，查询粒度为天级别，需传入时分秒参数，格式为yyyy-mm-dd hh:ii:ss，Month和BeginTime&amp;EndTime必传一个，如果有该字段则Month字段无效。BeginTime和EndTime必须一起传，且为同一月份，暂不支持跨月拉取。可拉取的数据是开通消耗账单后，且距今 18 个月内的数据。</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>周期结束时间，查询粒度为天级别，需传入时分秒参数，格式为yyyy-mm-dd hh:ii:ss，Month和BeginTime&amp;EndTime必传一个，如果有该字段则Month字段无效。BeginTime和EndTime必须一起传，且为同一月份，暂不支持跨月拉取。可拉取的数据是开通消耗账单后，且距今 18 个月内的数据。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>是否需要访问列表的总记录数，用于前端分页<br>1-表示需要， 0-表示不需要</p>
	NeedRecordNum *uint64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`

	// <p>月份，格式为yyyy-mm，Month和BeginTime&amp;EndTime必传一个，如果有传BeginTime&amp;EndTime则Month字段无效。不能早于开通消耗账单的月份，最多可拉取18个月内的数据。</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>查询指定产品信息</p>
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// <p>付费模式 prePay/postPay</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>资源ID，用于查询指定资源信息</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/555/41006">DescribeCostSummaryByResource</a></p><p>可通过 DescribeCostSummaryByResource 接口返回的 Data.ResourceId 获取，或在控制台资源页查看</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>产品名称代码</p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>项目ID:资源所属项目ID</p>
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>地域ID</p><p>取值参考：<a href="https://cloud.tencent.com/document/api/555/41007">DescribeCostSummaryByRegion</a></p><p>可通过 DescribeCostSummaryByRegion 接口返回的 Data.RegionId 获取，或在控制台地域列表查看</p>
	RegionId *string `json:"RegionId,omitnil,omitempty" name:"RegionId"`
}

func (r *DescribeCostDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCostDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "NeedRecordNum")
	delete(f, "Month")
	delete(f, "ProductCode")
	delete(f, "PayMode")
	delete(f, "ResourceId")
	delete(f, "BusinessCode")
	delete(f, "ProjectId")
	delete(f, "RegionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCostDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCostDetailResponseParams struct {
	// <p>消耗明细</p>
	DetailSet []*CostDetail `json:"DetailSet,omitnil,omitempty" name:"DetailSet"`

	// <p>记录数</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCostDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCostDetailResponseParams `json:"Response"`
}

func (r *DescribeCostDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCostDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCostExplorerSummaryRequestParams struct {
	// <p>周期开始时间，格式为yyyy-mm-dd hh:ii:ss</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>周期结束时间，格式为yyyy-mm-dd hh:ii:ss</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>账单类型：1-费用账单、2-消耗账单</p>
	BillType *string `json:"BillType,omitnil,omitempty" name:"BillType"`

	// <p>统计周期：日-day，月-month；</p>
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>分类维度（数据汇总维度），查询分类维度（请使用分类维度code入参）入参枚举值：<br>default=仅总计<br>feeType=费用类型<br>billType=账单类型<br>business=产品<br>product=子产品<br>region=地域<br>zone=可用区<br>actionType=交易类型<br>payMode =计费模式<br>tags=标签<br>project =项目<br>payerUin=支付者账号<br>ownerUin=使用者账号</p>
	Dimensions *string `json:"Dimensions,omitnil,omitempty" name:"Dimensions"`

	// <p>费用类型：cost-折后总费用，totalCost-原价费用</p>
	FeeType *string `json:"FeeType,omitnil,omitempty" name:"FeeType"`

	// <p>数量，每页最大值为100</p>
	PageSize *uint64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>起始页，当PageNo=1表示第一页， PageNo=2表示第二页，依次类推。</p>
	PageNo *uint64 `json:"PageNo,omitnil,omitempty" name:"PageNo"`

	// <p>分账标签键</p>
	TagKeyStr *string `json:"TagKeyStr,omitnil,omitempty" name:"TagKeyStr"`

	// <p>是否需要筛选框， 1-表示需要， 0-表示不需要，若不传默认不需要。</p>
	NeedConditionValue *string `json:"NeedConditionValue,omitnil,omitempty" name:"NeedConditionValue"`

	// <p>筛选参数</p>
	Conditions *AnalyseConditions `json:"Conditions,omitnil,omitempty" name:"Conditions"`
}

type DescribeCostExplorerSummaryRequest struct {
	*tchttp.BaseRequest
	
	// <p>周期开始时间，格式为yyyy-mm-dd hh:ii:ss</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>周期结束时间，格式为yyyy-mm-dd hh:ii:ss</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>账单类型：1-费用账单、2-消耗账单</p>
	BillType *string `json:"BillType,omitnil,omitempty" name:"BillType"`

	// <p>统计周期：日-day，月-month；</p>
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`

	// <p>分类维度（数据汇总维度），查询分类维度（请使用分类维度code入参）入参枚举值：<br>default=仅总计<br>feeType=费用类型<br>billType=账单类型<br>business=产品<br>product=子产品<br>region=地域<br>zone=可用区<br>actionType=交易类型<br>payMode =计费模式<br>tags=标签<br>project =项目<br>payerUin=支付者账号<br>ownerUin=使用者账号</p>
	Dimensions *string `json:"Dimensions,omitnil,omitempty" name:"Dimensions"`

	// <p>费用类型：cost-折后总费用，totalCost-原价费用</p>
	FeeType *string `json:"FeeType,omitnil,omitempty" name:"FeeType"`

	// <p>数量，每页最大值为100</p>
	PageSize *uint64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>起始页，当PageNo=1表示第一页， PageNo=2表示第二页，依次类推。</p>
	PageNo *uint64 `json:"PageNo,omitnil,omitempty" name:"PageNo"`

	// <p>分账标签键</p>
	TagKeyStr *string `json:"TagKeyStr,omitnil,omitempty" name:"TagKeyStr"`

	// <p>是否需要筛选框， 1-表示需要， 0-表示不需要，若不传默认不需要。</p>
	NeedConditionValue *string `json:"NeedConditionValue,omitnil,omitempty" name:"NeedConditionValue"`

	// <p>筛选参数</p>
	Conditions *AnalyseConditions `json:"Conditions,omitnil,omitempty" name:"Conditions"`
}

func (r *DescribeCostExplorerSummaryRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCostExplorerSummaryRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "BillType")
	delete(f, "PeriodType")
	delete(f, "Dimensions")
	delete(f, "FeeType")
	delete(f, "PageSize")
	delete(f, "PageNo")
	delete(f, "TagKeyStr")
	delete(f, "NeedConditionValue")
	delete(f, "Conditions")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCostExplorerSummaryRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCostExplorerSummaryResponseParams struct {
	// <p>数据条数</p>
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>表头信息</p>
	Header *AnalyseHeaderDetail `json:"Header,omitnil,omitempty" name:"Header"`

	// <p>数据明细</p>
	Detail []*AnalyseDetail `json:"Detail,omitnil,omitempty" name:"Detail"`

	// <p>数据总计</p>
	TotalDetail *AnalyseDetail `json:"TotalDetail,omitnil,omitempty" name:"TotalDetail"`

	// <p>筛选框</p>
	ConditionValue *AnalyseConditionDetail `json:"ConditionValue,omitnil,omitempty" name:"ConditionValue"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCostExplorerSummaryResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCostExplorerSummaryResponseParams `json:"Response"`
}

func (r *DescribeCostExplorerSummaryResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCostExplorerSummaryResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCostSummaryByProductRequestParams struct {
	// 目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 每次获取数据量，最大值为100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量,默认从0开始
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 查询账单数据的用户UIN
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// 是否需要返回记录数量，0不需要，1需要，默认不需要
	NeedRecordNum *uint64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`
}

type DescribeCostSummaryByProductRequest struct {
	*tchttp.BaseRequest
	
	// 目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 每次获取数据量，最大值为100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量,默认从0开始
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 查询账单数据的用户UIN
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// 是否需要返回记录数量，0不需要，1需要，默认不需要
	NeedRecordNum *uint64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`
}

func (r *DescribeCostSummaryByProductRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCostSummaryByProductRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "PayerUin")
	delete(f, "NeedRecordNum")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCostSummaryByProductRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCostSummaryByProductResponseParams struct {
	// 数据是否准备好，0未准备好，1准备好
	Ready *uint64 `json:"Ready,omitnil,omitempty" name:"Ready"`

	// 消耗详情
	Total *ConsumptionSummaryTotal `json:"Total,omitnil,omitempty" name:"Total"`

	// 消耗按产品汇总详情
	Data []*ConsumptionBusinessSummaryDataItem `json:"Data,omitnil,omitempty" name:"Data"`

	// 记录数量，NeedRecordNum为0时返回null
	RecordNum *uint64 `json:"RecordNum,omitnil,omitempty" name:"RecordNum"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCostSummaryByProductResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCostSummaryByProductResponseParams `json:"Response"`
}

func (r *DescribeCostSummaryByProductResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCostSummaryByProductResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCostSummaryByProjectRequestParams struct {
	// 目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 每次获取数据量，最大值为100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量,默认从0开始
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 查询账单数据的用户UIN
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// 是否需要返回记录数量，0不需要，1需要，默认不需要
	NeedRecordNum *uint64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`
}

type DescribeCostSummaryByProjectRequest struct {
	*tchttp.BaseRequest
	
	// 目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 每次获取数据量，最大值为100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量,默认从0开始
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 查询账单数据的用户UIN
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// 是否需要返回记录数量，0不需要，1需要，默认不需要
	NeedRecordNum *uint64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`
}

func (r *DescribeCostSummaryByProjectRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCostSummaryByProjectRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "PayerUin")
	delete(f, "NeedRecordNum")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCostSummaryByProjectRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCostSummaryByProjectResponseParams struct {
	// 数据是否准备好，0未准备好，1准备好
	Ready *uint64 `json:"Ready,omitnil,omitempty" name:"Ready"`

	// 消耗详情
	Total *ConsumptionSummaryTotal `json:"Total,omitnil,omitempty" name:"Total"`

	// 消耗按业务汇总详情
	Data []*ConsumptionProjectSummaryDataItem `json:"Data,omitnil,omitempty" name:"Data"`

	// 记录数量，NeedRecordNum为0时返回null
	RecordNum *uint64 `json:"RecordNum,omitnil,omitempty" name:"RecordNum"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCostSummaryByProjectResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCostSummaryByProjectResponseParams `json:"Response"`
}

func (r *DescribeCostSummaryByProjectResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCostSummaryByProjectResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCostSummaryByRegionRequestParams struct {
	// 目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 每次获取数据量，最大值为100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量,默认从0开始
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 查询账单数据的用户UIN
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// 是否需要返回记录数量，0不需要，1需要，默认不需要
	NeedRecordNum *uint64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`
}

type DescribeCostSummaryByRegionRequest struct {
	*tchttp.BaseRequest
	
	// 目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 每次获取数据量，最大值为100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量,默认从0开始
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 查询账单数据的用户UIN
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// 是否需要返回记录数量，0不需要，1需要，默认不需要
	NeedRecordNum *uint64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`
}

func (r *DescribeCostSummaryByRegionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCostSummaryByRegionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "PayerUin")
	delete(f, "NeedRecordNum")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCostSummaryByRegionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCostSummaryByRegionResponseParams struct {
	// 数据是否准备好，0未准备好，1准备好
	Ready *uint64 `json:"Ready,omitnil,omitempty" name:"Ready"`

	// 消耗详情
	Total *ConsumptionSummaryTotal `json:"Total,omitnil,omitempty" name:"Total"`

	// 消耗按地域汇总详情
	Data []*ConsumptionRegionSummaryDataItem `json:"Data,omitnil,omitempty" name:"Data"`

	// 记录数量，NeedRecordNum为0时返回null
	RecordNum *uint64 `json:"RecordNum,omitnil,omitempty" name:"RecordNum"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCostSummaryByRegionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCostSummaryByRegionResponseParams `json:"Response"`
}

func (r *DescribeCostSummaryByRegionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCostSummaryByRegionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCostSummaryByResourceRequestParams struct {
	// <p>目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>每次获取数据量，最大值为100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量,默认从0开始</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>查询账单数据的用户UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// <p>是否需要返回记录数量，0不需要，1需要，默认不需要</p>
	NeedRecordNum *uint64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`

	// <p>是否需要返回过滤条件，0不需要，1需要，默认不需要</p>
	NeedConditionValue *uint64 `json:"NeedConditionValue,omitnil,omitempty" name:"NeedConditionValue"`

	// <p>过滤条件，只支持ResourceKeyword(资源关键字，支持资源id及资源名称模糊查询)，ProjectIds（项目id），RegionIds(地域id)，PayModes(付费模式，可选prePay和postPay)，HideFreeCost（是否隐藏0元流水，可选0和1），OrderByCost（按费用排序规则，可选desc和asc）</p>
	Conditions *Conditions `json:"Conditions,omitnil,omitempty" name:"Conditions"`

	// <p>分账标签键，用户自定义</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>分账标签值，该参数为空表示该标签键下未设置标签值的记录</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type DescribeCostSummaryByResourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据，例如 BeginTime为2018-09，EndTime 为 2018-09，查询结果是 2018 年 9 月数据。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>每次获取数据量，最大值为100</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量,默认从0开始</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>查询账单数据的用户UIN</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// <p>是否需要返回记录数量，0不需要，1需要，默认不需要</p>
	NeedRecordNum *uint64 `json:"NeedRecordNum,omitnil,omitempty" name:"NeedRecordNum"`

	// <p>是否需要返回过滤条件，0不需要，1需要，默认不需要</p>
	NeedConditionValue *uint64 `json:"NeedConditionValue,omitnil,omitempty" name:"NeedConditionValue"`

	// <p>过滤条件，只支持ResourceKeyword(资源关键字，支持资源id及资源名称模糊查询)，ProjectIds（项目id），RegionIds(地域id)，PayModes(付费模式，可选prePay和postPay)，HideFreeCost（是否隐藏0元流水，可选0和1），OrderByCost（按费用排序规则，可选desc和asc）</p>
	Conditions *Conditions `json:"Conditions,omitnil,omitempty" name:"Conditions"`

	// <p>分账标签键，用户自定义</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>分账标签值，该参数为空表示该标签键下未设置标签值的记录</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

func (r *DescribeCostSummaryByResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCostSummaryByResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "PayerUin")
	delete(f, "NeedRecordNum")
	delete(f, "NeedConditionValue")
	delete(f, "Conditions")
	delete(f, "TagKey")
	delete(f, "TagValue")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCostSummaryByResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCostSummaryByResourceResponseParams struct {
	// <p>数据是否准备好，0未准备好，1准备好</p>
	Ready *uint64 `json:"Ready,omitnil,omitempty" name:"Ready"`

	// <p>消耗详情</p>
	Total *ConsumptionSummaryTotal `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>过滤条件</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConditionValue *ConsumptionResourceSummaryConditionValue `json:"ConditionValue,omitnil,omitempty" name:"ConditionValue"`

	// <p>记录数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RecordNum *uint64 `json:"RecordNum,omitnil,omitempty" name:"RecordNum"`

	// <p>资源消耗详情</p>
	Data []*ConsumptionResourceSummaryDataItem `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCostSummaryByResourceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCostSummaryByResourceResponseParams `json:"Response"`
}

func (r *DescribeCostSummaryByResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCostSummaryByResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCostSummaryByTagRequestParams struct {
	// <p>周期开始时间</p><p>参数格式：yyyy-mm-dd hh:ii:ss</p><p>需传入时分秒，目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据（传入的时分秒不参与范围裁剪），例如 BeginTime为2025-12-01 00:00:00，EndTime 为 2025-12-31 23:59:59，查询结果是 2025 年 12 月数据。</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>周期结束时间</p><p>参数格式：yyyy-mm-dd hh:ii:ss</p><p>需传入时分秒，目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据（传入的时分秒不参与范围裁剪），例如 BeginTime为2025-12-01 00:00:00，EndTime 为 2025-12-31 23:59:59，查询结果是 2025 年 12 月数据。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 分账标签键，用户自定义
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`
}

type DescribeCostSummaryByTagRequest struct {
	*tchttp.BaseRequest
	
	// <p>周期开始时间</p><p>参数格式：yyyy-mm-dd hh:ii:ss</p><p>需传入时分秒，目前必须和EndTime相同月份，不支持跨月查询，且查询结果是整月数据（传入的时分秒不参与范围裁剪），例如 BeginTime为2025-12-01 00:00:00，EndTime 为 2025-12-31 23:59:59，查询结果是 2025 年 12 月数据。</p>
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// <p>周期结束时间</p><p>参数格式：yyyy-mm-dd hh:ii:ss</p><p>需传入时分秒，目前必须和BeginTime为相同月份，不支持跨月查询，且查询结果是整月数据（传入的时分秒不参与范围裁剪），例如 BeginTime为2025-12-01 00:00:00，EndTime 为 2025-12-31 23:59:59，查询结果是 2025 年 12 月数据。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 分账标签键，用户自定义
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`
}

func (r *DescribeCostSummaryByTagRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCostSummaryByTagRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BeginTime")
	delete(f, "EndTime")
	delete(f, "TagKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCostSummaryByTagRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCostSummaryByTagResponseParams struct {
	// 数据是否准备好，0准备中，1已就绪。
	Ready *uint64 `json:"Ready,omitnil,omitempty" name:"Ready"`

	// 各标签值消耗分布详情
	SummaryOverview []*TagSummaryOverviewItem `json:"SummaryOverview,omitnil,omitempty" name:"SummaryOverview"`

	// 总计
	SummaryTotal *SummaryTotal `json:"SummaryTotal,omitnil,omitempty" name:"SummaryTotal"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCostSummaryByTagResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCostSummaryByTagResponseParams `json:"Response"`
}

func (r *DescribeCostSummaryByTagResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCostSummaryByTagResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDealsByCondRequestParams struct {
	// <p>开始时间 2016-01-01 00:00:00</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间 2016-02-01 00:00:00 建议跨度不超过3个月</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>一页多少条数据，默认是20条，最大不超过1000</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>第多少页，从0开始，默认是0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>订单状态</p><p>枚举值：</p><ul><li>1：  待支付</li><li>2：  已支付</li><li>3：  发货中</li><li>4：  已发货</li><li>5：  发货失败</li><li>6：  已退款</li><li>7：  已取消</li><li>8：  订单过期</li><li>9 ：  订单已失效</li><li>10：  产品已失效</li><li>11：  代付拒绝</li><li>12：  支付中</li><li>13：  退款中</li><li>30：  服务市场订单待用户确认完成</li></ul><p>默认值：4（已发货，成功的订单）</p><p>其中，状态2、3、5、12、13、30 在<a href="https://console.cloud.tencent.com/expense/deal">控制台</a>统一显示“处理中”；<br>状态4 在<a href="https://console.cloud.tencent.com/expense/deal">控制台</a>中显示交易成功；<br>状态9、10 在<a href="https://console.cloud.tencent.com/expense/deal">控制台</a>中无对应状态</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>子订单号</p>
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// <p>大订单号</p>
	BigDealId *string `json:"BigDealId,omitnil,omitempty" name:"BigDealId"`

	// <p>资源id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>订单状态</p>
	StatusSet []*int64 `json:"StatusSet,omitnil,omitempty" name:"StatusSet"`
}

type DescribeDealsByCondRequest struct {
	*tchttp.BaseRequest
	
	// <p>开始时间 2016-01-01 00:00:00</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间 2016-02-01 00:00:00 建议跨度不超过3个月</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>一页多少条数据，默认是20条，最大不超过1000</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>第多少页，从0开始，默认是0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>订单状态</p><p>枚举值：</p><ul><li>1：  待支付</li><li>2：  已支付</li><li>3：  发货中</li><li>4：  已发货</li><li>5：  发货失败</li><li>6：  已退款</li><li>7：  已取消</li><li>8：  订单过期</li><li>9 ：  订单已失效</li><li>10：  产品已失效</li><li>11：  代付拒绝</li><li>12：  支付中</li><li>13：  退款中</li><li>30：  服务市场订单待用户确认完成</li></ul><p>默认值：4（已发货，成功的订单）</p><p>其中，状态2、3、5、12、13、30 在<a href="https://console.cloud.tencent.com/expense/deal">控制台</a>统一显示“处理中”；<br>状态4 在<a href="https://console.cloud.tencent.com/expense/deal">控制台</a>中显示交易成功；<br>状态9、10 在<a href="https://console.cloud.tencent.com/expense/deal">控制台</a>中无对应状态</p>
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>子订单号</p>
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// <p>大订单号</p>
	BigDealId *string `json:"BigDealId,omitnil,omitempty" name:"BigDealId"`

	// <p>资源id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>订单状态</p>
	StatusSet []*int64 `json:"StatusSet,omitnil,omitempty" name:"StatusSet"`
}

func (r *DescribeDealsByCondRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDealsByCondRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Status")
	delete(f, "OrderId")
	delete(f, "BigDealId")
	delete(f, "ResourceId")
	delete(f, "StatusSet")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDealsByCondRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDealsByCondResponseParams struct {
	// <p>订单列表</p>
	Deals []*Deal `json:"Deals,omitnil,omitempty" name:"Deals"`

	// <p>订单总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDealsByCondResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDealsByCondResponseParams `json:"Response"`
}

func (r *DescribeDealsByCondResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDealsByCondResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDosageCosDetailByDateRequestParams struct {
	// 查询用量开始时间，格式为yyyy-mm-dd，例如：2020-09-01
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// 查询用量结束时间，格式为yyyy-mm-dd，例如：2020-09-30（与开始时间同月，不支持跨月查询）
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// COS 存储桶名称，可通过Get Service 接口是用来获取请求者名下的所有存储空间列表（Bucket list）https://cloud.tencent.com/document/product/436/8291
	BucketName *string `json:"BucketName,omitnil,omitempty" name:"BucketName"`
}

type DescribeDosageCosDetailByDateRequest struct {
	*tchttp.BaseRequest
	
	// 查询用量开始时间，格式为yyyy-mm-dd，例如：2020-09-01
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// 查询用量结束时间，格式为yyyy-mm-dd，例如：2020-09-30（与开始时间同月，不支持跨月查询）
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// COS 存储桶名称，可通过Get Service 接口是用来获取请求者名下的所有存储空间列表（Bucket list）https://cloud.tencent.com/document/product/436/8291
	BucketName *string `json:"BucketName,omitnil,omitempty" name:"BucketName"`
}

func (r *DescribeDosageCosDetailByDateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDosageCosDetailByDateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartDate")
	delete(f, "EndDate")
	delete(f, "BucketName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDosageCosDetailByDateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDosageCosDetailByDateResponseParams struct {
	// 用量数组
	DetailSets []*CosDetailSets `json:"DetailSets,omitnil,omitempty" name:"DetailSets"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDosageCosDetailByDateResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDosageCosDetailByDateResponseParams `json:"Response"`
}

func (r *DescribeDosageCosDetailByDateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDosageCosDetailByDateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeDosageDetail struct {
	// 日期
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// 账号 ID 是用户在腾讯云的唯一账号标识
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// 用量统计类型
	DosageType *string `json:"DosageType,omitnil,omitempty" name:"DosageType"`

	// 产品编码
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 子产品编码
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// 组件类型编码
	BillingItemCode *string `json:"BillingItemCode,omitnil,omitempty" name:"BillingItemCode"`

	// 组件编码
	SubBillingItemCode *string `json:"SubBillingItemCode,omitnil,omitempty" name:"SubBillingItemCode"`

	// 产品名称
	ProductCodeName *string `json:"ProductCodeName,omitnil,omitempty" name:"ProductCodeName"`

	// 子产品名称
	SubProductCodeName *string `json:"SubProductCodeName,omitnil,omitempty" name:"SubProductCodeName"`

	// 组件类型
	BillingItemCodeName *string `json:"BillingItemCodeName,omitnil,omitempty" name:"BillingItemCodeName"`

	// 组件
	SubBillingItemCodeName *string `json:"SubBillingItemCodeName,omitnil,omitempty" name:"SubBillingItemCodeName"`

	// 用量单位
	DosageUnit *string `json:"DosageUnit,omitnil,omitempty" name:"DosageUnit"`

	// 用量起始时间
	DosageBeginTime *string `json:"DosageBeginTime,omitnil,omitempty" name:"DosageBeginTime"`

	// 用量截止时间
	DosageEndTime *string `json:"DosageEndTime,omitnil,omitempty" name:"DosageEndTime"`

	// 标准用量
	DosageValue *float64 `json:"DosageValue,omitnil,omitempty" name:"DosageValue"`

	// 抵扣用量
	DeductValue *float64 `json:"DeductValue,omitnil,omitempty" name:"DeductValue"`

	// 抵扣余量
	RemainValue *float64 `json:"RemainValue,omitnil,omitempty" name:"RemainValue"`

	// <p>应用/资源实例 ID</p>
	SdkAppId *string `json:"SdkAppId,omitnil,omitempty" name:"SdkAppId"`

	// 其他信息
	AttrStr []*JsonObject `json:"AttrStr,omitnil,omitempty" name:"AttrStr"`

	// 用量模板名称
	SheetName []*string `json:"SheetName,omitnil,omitempty" name:"SheetName"`
}

// Predefined struct for user
type DescribeDosageDetailByDateRequestParams struct {
	// 查询账单开始日期，如 2019-01-01
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// 查询账单结束日期，如 2019-01-01， 时间跨度不超过7天
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// 互动直播：
	// 10194   互动直播-核心机房           :
	// 10195   互动直播-边缘机房
	// 
	// cdn业务：
	// 102383：CDN静态加速流量(国内)
	// 102384：CDN静态加速带宽(国内)
	// 102385：CDN静态加速流量(海外)
	// 102386：CDN静态加速带宽(海外)
	// 
	// 100967：弹性公网IP-按流量计费
	// 101065：公网负载均衡-按流量计费
	// 
	// 视频直播
	// 10226 视频直播流量(国内)
	// 10227 视频直播带宽(国内)
	// 100763 视频直播流量(海外)
	// 100762 视频直播宽带(海外)
	// 
	// 仅支持以上产品
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 查询域名 例如 www.qq.com
	// 非CDN业务查询时传入空字符串，返回的值为空
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 1、如果为空，则返回EIP或CLB所有实例的明细；
	// 2、如果传入实例名，则返回该实例明细
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 支付者的账号 ID（账号 ID 是用户在腾讯云的唯一账号标识），默认查询本账号账单，如集团管理账号需查询成员账号自付的账单，该字段需入参成员账号UIN
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`
}

type DescribeDosageDetailByDateRequest struct {
	*tchttp.BaseRequest
	
	// 查询账单开始日期，如 2019-01-01
	StartDate *string `json:"StartDate,omitnil,omitempty" name:"StartDate"`

	// 查询账单结束日期，如 2019-01-01， 时间跨度不超过7天
	EndDate *string `json:"EndDate,omitnil,omitempty" name:"EndDate"`

	// 互动直播：
	// 10194   互动直播-核心机房           :
	// 10195   互动直播-边缘机房
	// 
	// cdn业务：
	// 102383：CDN静态加速流量(国内)
	// 102384：CDN静态加速带宽(国内)
	// 102385：CDN静态加速流量(海外)
	// 102386：CDN静态加速带宽(海外)
	// 
	// 100967：弹性公网IP-按流量计费
	// 101065：公网负载均衡-按流量计费
	// 
	// 视频直播
	// 10226 视频直播流量(国内)
	// 10227 视频直播带宽(国内)
	// 100763 视频直播流量(海外)
	// 100762 视频直播宽带(海外)
	// 
	// 仅支持以上产品
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 查询域名 例如 www.qq.com
	// 非CDN业务查询时传入空字符串，返回的值为空
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// 1、如果为空，则返回EIP或CLB所有实例的明细；
	// 2、如果传入实例名，则返回该实例明细
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`

	// 支付者的账号 ID（账号 ID 是用户在腾讯云的唯一账号标识），默认查询本账号账单，如集团管理账号需查询成员账号自付的账单，该字段需入参成员账号UIN
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`
}

func (r *DescribeDosageDetailByDateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDosageDetailByDateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartDate")
	delete(f, "EndDate")
	delete(f, "ProductCode")
	delete(f, "Domain")
	delete(f, "InstanceID")
	delete(f, "PayerUin")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDosageDetailByDateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDosageDetailByDateResponseParams struct {
	// 计量单位
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 用量数组
	DetailSets []*DetailSet `json:"DetailSets,omitnil,omitempty" name:"DetailSets"`

	// 错误码
	RetCode *int64 `json:"RetCode,omitnil,omitempty" name:"RetCode"`

	// 错误信息
	RetMsg *string `json:"RetMsg,omitnil,omitempty" name:"RetMsg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDosageDetailByDateResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDosageDetailByDateResponseParams `json:"Response"`
}

func (r *DescribeDosageDetailByDateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDosageDetailByDateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDosageDetailListRequestParams struct {
	// 用量起始时间，如：2023-02-01
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 用量截止时间，如：2023-02-28
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 产品编码，已支持查询的产品如下：
	// p_ccc（云联络中心）
	// p_rav（实时音视频）
	// p_pstn（号码保护）
	// p_smh（智能媒资托管）
	// p_coding_devops（CODING DevOps）
	// p_dsa（全球IP应用加速）
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 数据偏移量（从0开始）
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 单次数据量（最大3000）
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 用量统计类型：用量明细的数据统计汇总周期类型，包括minute-按5分钟汇总、hour-按小时汇总、day-按天汇总、month-按月汇总、comm-其他，默认查询所有类型明细，目前各产品已支持的统计类型如下：
	// p_ccc（云联络中心）：comm、day
	// p_rav（实时音视频）：minute、day
	// p_pstn（号码保护）：comm
	// p_smh（智能媒资托管）：day
	// p_coding_devops（CODING DevOps）：comm、day
	// p_dsa（全球IP应用加速）：minute
	DosageType *string `json:"DosageType,omitnil,omitempty" name:"DosageType"`
}

type DescribeDosageDetailListRequest struct {
	*tchttp.BaseRequest
	
	// 用量起始时间，如：2023-02-01
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 用量截止时间，如：2023-02-28
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 产品编码，已支持查询的产品如下：
	// p_ccc（云联络中心）
	// p_rav（实时音视频）
	// p_pstn（号码保护）
	// p_smh（智能媒资托管）
	// p_coding_devops（CODING DevOps）
	// p_dsa（全球IP应用加速）
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 数据偏移量（从0开始）
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 单次数据量（最大3000）
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 用量统计类型：用量明细的数据统计汇总周期类型，包括minute-按5分钟汇总、hour-按小时汇总、day-按天汇总、month-按月汇总、comm-其他，默认查询所有类型明细，目前各产品已支持的统计类型如下：
	// p_ccc（云联络中心）：comm、day
	// p_rav（实时音视频）：minute、day
	// p_pstn（号码保护）：comm
	// p_smh（智能媒资托管）：day
	// p_coding_devops（CODING DevOps）：comm、day
	// p_dsa（全球IP应用加速）：minute
	DosageType *string `json:"DosageType,omitnil,omitempty" name:"DosageType"`
}

func (r *DescribeDosageDetailListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDosageDetailListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "ProductCode")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "DosageType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDosageDetailListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDosageDetailListResponseParams struct {
	// 用量明细集合
	Record []*DescribeDosageDetail `json:"Record,omitnil,omitempty" name:"Record"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDosageDetailListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDosageDetailListResponseParams `json:"Response"`
}

func (r *DescribeDosageDetailListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDosageDetailListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGatherResourceRequestParams struct {
	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，以此类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>分账单元唯一标识，用作筛选</p>
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// <p>资源目录类别，枚举值如下：<br>all - 全部<br>none - 未归集</p><p>枚举值：</p><ul><li>all： 全部</li><li>none： 未归集</li><li>allocation： 已公摊资源</li><li>gather： 已归集资源</li></ul>
	GatherType *string `json:"GatherType,omitnil,omitempty" name:"GatherType"`

	// <p>排序字段，枚举值如下：<br>realCost  - 折后总价<br>cashPayAmount - 现金金额<br>voucherPayAmount - 代金券金额<br>incentivePayAmount  - 赠送金金额<br>transferPayAmount -分成金金额</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>排序类型，枚举值如下：<br>asc - 升序<br>desc - 降序</p>
	SortType *string `json:"SortType,omitnil,omitempty" name:"SortType"`

	// <p>产品编码，用作筛选</p>
	BusinessCodes []*string `json:"BusinessCodes,omitnil,omitempty" name:"BusinessCodes"`

	// <p>子产品编码，用作筛选</p>
	ProductCodes []*string `json:"ProductCodes,omitnil,omitempty" name:"ProductCodes"`

	// <p>组件名称编码，用作筛选</p>
	ItemCodes []*string `json:"ItemCodes,omitnil,omitempty" name:"ItemCodes"`

	// <p>地域ID，用作筛选</p>
	RegionIds []*uint64 `json:"RegionIds,omitnil,omitempty" name:"RegionIds"`

	// <p>实例类型编码，用作筛选</p>
	InstanceTypes []*string `json:"InstanceTypes,omitnil,omitempty" name:"InstanceTypes"`

	// <p>计费模式编码，用作筛选</p>
	PayModes []*string `json:"PayModes,omitnil,omitempty" name:"PayModes"`

	// <p>操作者UIN，用作筛选</p>
	OperateUins []*string `json:"OperateUins,omitnil,omitempty" name:"OperateUins"`

	// <p>使用者UIN，用作筛选</p>
	OwnerUins []*string `json:"OwnerUins,omitnil,omitempty" name:"OwnerUins"`

	// <p>模糊搜索：支持标签、资源id、资源别名</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// <p>标签，用作筛选</p>
	Tag []*string `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>项目ID，用作筛选</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>交易类型编码，用作筛选</p>
	ActionTypes []*string `json:"ActionTypes,omitnil,omitempty" name:"ActionTypes"`
}

type DescribeGatherResourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>数量，最大值为1000</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，以此类推</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>账单月份，格式为2024-02，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`

	// <p>分账单元唯一标识，用作筛选</p>
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// <p>资源目录类别，枚举值如下：<br>all - 全部<br>none - 未归集</p><p>枚举值：</p><ul><li>all： 全部</li><li>none： 未归集</li><li>allocation： 已公摊资源</li><li>gather： 已归集资源</li></ul>
	GatherType *string `json:"GatherType,omitnil,omitempty" name:"GatherType"`

	// <p>排序字段，枚举值如下：<br>realCost  - 折后总价<br>cashPayAmount - 现金金额<br>voucherPayAmount - 代金券金额<br>incentivePayAmount  - 赠送金金额<br>transferPayAmount -分成金金额</p>
	Sort *string `json:"Sort,omitnil,omitempty" name:"Sort"`

	// <p>排序类型，枚举值如下：<br>asc - 升序<br>desc - 降序</p>
	SortType *string `json:"SortType,omitnil,omitempty" name:"SortType"`

	// <p>产品编码，用作筛选</p>
	BusinessCodes []*string `json:"BusinessCodes,omitnil,omitempty" name:"BusinessCodes"`

	// <p>子产品编码，用作筛选</p>
	ProductCodes []*string `json:"ProductCodes,omitnil,omitempty" name:"ProductCodes"`

	// <p>组件名称编码，用作筛选</p>
	ItemCodes []*string `json:"ItemCodes,omitnil,omitempty" name:"ItemCodes"`

	// <p>地域ID，用作筛选</p>
	RegionIds []*uint64 `json:"RegionIds,omitnil,omitempty" name:"RegionIds"`

	// <p>实例类型编码，用作筛选</p>
	InstanceTypes []*string `json:"InstanceTypes,omitnil,omitempty" name:"InstanceTypes"`

	// <p>计费模式编码，用作筛选</p>
	PayModes []*string `json:"PayModes,omitnil,omitempty" name:"PayModes"`

	// <p>操作者UIN，用作筛选</p>
	OperateUins []*string `json:"OperateUins,omitnil,omitempty" name:"OperateUins"`

	// <p>使用者UIN，用作筛选</p>
	OwnerUins []*string `json:"OwnerUins,omitnil,omitempty" name:"OwnerUins"`

	// <p>模糊搜索：支持标签、资源id、资源别名</p>
	SearchKey *string `json:"SearchKey,omitnil,omitempty" name:"SearchKey"`

	// <p>标签，用作筛选</p>
	Tag []*string `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>项目ID，用作筛选</p>
	ProjectIds []*string `json:"ProjectIds,omitnil,omitempty" name:"ProjectIds"`

	// <p>交易类型编码，用作筛选</p>
	ActionTypes []*string `json:"ActionTypes,omitnil,omitempty" name:"ActionTypes"`
}

func (r *DescribeGatherResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGatherResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Month")
	delete(f, "TreeNodeUniqKey")
	delete(f, "GatherType")
	delete(f, "Sort")
	delete(f, "SortType")
	delete(f, "BusinessCodes")
	delete(f, "ProductCodes")
	delete(f, "ItemCodes")
	delete(f, "RegionIds")
	delete(f, "InstanceTypes")
	delete(f, "PayModes")
	delete(f, "OperateUins")
	delete(f, "OwnerUins")
	delete(f, "SearchKey")
	delete(f, "Tag")
	delete(f, "ProjectIds")
	delete(f, "ActionTypes")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGatherResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGatherResourceResponseParams struct {
	// <p>总条数</p>
	RecordNum *int64 `json:"RecordNum,omitnil,omitempty" name:"RecordNum"`

	// <p>资源归集汇总</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	GatherResourceSummary []*GatherResourceSummary `json:"GatherResourceSummary,omitnil,omitempty" name:"GatherResourceSummary"`

	// <p>数据更新时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LastUpdateTime *string `json:"LastUpdateTime,omitnil,omitempty" name:"LastUpdateTime"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGatherResourceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGatherResourceResponseParams `json:"Response"`
}

func (r *DescribeGatherResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGatherResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGatherRuleDetailRequestParams struct {
	// <p>所查询归集规则ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type DescribeGatherRuleDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>所查询归集规则ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *DescribeGatherRuleDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGatherRuleDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGatherRuleDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGatherRuleDetailResponseParams struct {
	// <p>归集规则ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>归集规则所属UIN</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>归集规则最后更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>归集规则详情</p>
	RuleDetail *AllocationRuleExpression `json:"RuleDetail,omitnil,omitempty" name:"RuleDetail"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGatherRuleDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGatherRuleDetailResponseParams `json:"Response"`
}

func (r *DescribeGatherRuleDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGatherRuleDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeOrgMemberAccountBalanceData struct {
	// <p>成员账号Uin</p>
	MemberUin *string `json:"MemberUin,omitnil,omitempty" name:"MemberUin"`

	// <p>成员名称</p>
	MemberName *string `json:"MemberName,omitnil,omitempty" name:"MemberName"`

	// <p>是否为信用账户</p>
	IsCreditAccount *bool `json:"IsCreditAccount,omitnil,omitempty" name:"IsCreditAccount"`

	// <p>当前真实可用余额</p><p>单位：分</p>
	RealBalance *float64 `json:"RealBalance,omitnil,omitempty" name:"RealBalance"`

	// <p>现金账户余额</p><p>单位：分</p>
	CashAccountBalance *float64 `json:"CashAccountBalance,omitnil,omitempty" name:"CashAccountBalance"`

	// <p>信用额度</p><p>单位：分</p><p>信用额度 = 基础信用额度 + 临时信用额度</p>
	CreditAmount *float64 `json:"CreditAmount,omitnil,omitempty" name:"CreditAmount"`

	// <p>临时信用额度</p><p>单位：分</p>
	TempCredit *float64 `json:"TempCredit,omitnil,omitempty" name:"TempCredit"`

	// <p>基础信用额度</p><p>单位：分</p>
	BasicCreditAmount *float64 `json:"BasicCreditAmount,omitnil,omitempty" name:"BasicCreditAmount"`

	// <p>欠费金额</p><p>单位：分</p>
	OweAmount *float64 `json:"OweAmount,omitnil,omitempty" name:"OweAmount"`
}

// Predefined struct for user
type DescribeOrgMemberAccountBalanceRequestParams struct {
	// <p>页码</p><p>默认值：1</p><p>取值范围≥1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>单页大小</p><p>取值范围：[1, 10]</p><p>默认值：10</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>成员uin列表</p><p>入参限制：元素必须为纯数字字符串，并且元素个数不能大于10</p><p>为空时返回当前组织内所有成员的账户余额信息，不为空时返回指定成员的账户余额信息</p>
	MemberUins []*string `json:"MemberUins,omitnil,omitempty" name:"MemberUins"`
}

type DescribeOrgMemberAccountBalanceRequest struct {
	*tchttp.BaseRequest
	
	// <p>页码</p><p>默认值：1</p><p>取值范围≥1</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// <p>单页大小</p><p>取值范围：[1, 10]</p><p>默认值：10</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>成员uin列表</p><p>入参限制：元素必须为纯数字字符串，并且元素个数不能大于10</p><p>为空时返回当前组织内所有成员的账户余额信息，不为空时返回指定成员的账户余额信息</p>
	MemberUins []*string `json:"MemberUins,omitnil,omitempty" name:"MemberUins"`
}

func (r *DescribeOrgMemberAccountBalanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOrgMemberAccountBalanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PageNumber")
	delete(f, "PageSize")
	delete(f, "MemberUins")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeOrgMemberAccountBalanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOrgMemberAccountBalanceResponseParams struct {
	// <p>成员账户余额列表</p>
	Data []*DescribeOrgMemberAccountBalanceData `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>总记录数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>当前页实际返回数量</p>
	PageSize *int64 `json:"PageSize,omitnil,omitempty" name:"PageSize"`

	// <p>当前页码</p>
	PageNumber *int64 `json:"PageNumber,omitnil,omitempty" name:"PageNumber"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeOrgMemberAccountBalanceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeOrgMemberAccountBalanceResponseParams `json:"Response"`
}

func (r *DescribeOrgMemberAccountBalanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOrgMemberAccountBalanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRenewInstancesRequestParams struct {
	// 每页的最大实例条数。 取值范围：1~100。
	MaxResults *uint64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// 查询返回结果下一页的令牌。首次调用 API 不需要NextToken。
	NextToken *string `json:"NextToken,omitnil,omitempty" name:"NextToken"`

	// 获取实例的排序方向。枚举值如下：
	// false=正序（默认）
	// true=倒序
	Reverse *bool `json:"Reverse,omitnil,omitempty" name:"Reverse"`

	// 续费标识。多个值用英文逗号分隔。枚举值如下：
	// NOTIFY_AND_MANUAL_RENEW：手动续费
	// NOTIFY_AND_AUTO_RENEW：自动续费
	// DISABLE_NOTIFY_AND_MANUAL_RENEW：到期不续
	RenewFlagList []*string `json:"RenewFlagList,omitnil,omitempty" name:"RenewFlagList"`

	// 实例ID。多个ID用英文逗号分隔，最多不超过100个。
	InstanceIdList []*string `json:"InstanceIdList,omitnil,omitempty" name:"InstanceIdList"`

	// 到期时间段起，格式为yyyy-MM-dd HH:mm:ss。
	ExpireTimeStart *string `json:"ExpireTimeStart,omitnil,omitempty" name:"ExpireTimeStart"`

	// 到期时间段止，格式为yyyy-MM-dd HH:mm:ss。
	ExpireTimeEnd *string `json:"ExpireTimeEnd,omitnil,omitempty" name:"ExpireTimeEnd"`
}

type DescribeRenewInstancesRequest struct {
	*tchttp.BaseRequest
	
	// 每页的最大实例条数。 取值范围：1~100。
	MaxResults *uint64 `json:"MaxResults,omitnil,omitempty" name:"MaxResults"`

	// 查询返回结果下一页的令牌。首次调用 API 不需要NextToken。
	NextToken *string `json:"NextToken,omitnil,omitempty" name:"NextToken"`

	// 获取实例的排序方向。枚举值如下：
	// false=正序（默认）
	// true=倒序
	Reverse *bool `json:"Reverse,omitnil,omitempty" name:"Reverse"`

	// 续费标识。多个值用英文逗号分隔。枚举值如下：
	// NOTIFY_AND_MANUAL_RENEW：手动续费
	// NOTIFY_AND_AUTO_RENEW：自动续费
	// DISABLE_NOTIFY_AND_MANUAL_RENEW：到期不续
	RenewFlagList []*string `json:"RenewFlagList,omitnil,omitempty" name:"RenewFlagList"`

	// 实例ID。多个ID用英文逗号分隔，最多不超过100个。
	InstanceIdList []*string `json:"InstanceIdList,omitnil,omitempty" name:"InstanceIdList"`

	// 到期时间段起，格式为yyyy-MM-dd HH:mm:ss。
	ExpireTimeStart *string `json:"ExpireTimeStart,omitnil,omitempty" name:"ExpireTimeStart"`

	// 到期时间段止，格式为yyyy-MM-dd HH:mm:ss。
	ExpireTimeEnd *string `json:"ExpireTimeEnd,omitnil,omitempty" name:"ExpireTimeEnd"`
}

func (r *DescribeRenewInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRenewInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "MaxResults")
	delete(f, "NextToken")
	delete(f, "Reverse")
	delete(f, "RenewFlagList")
	delete(f, "InstanceIdList")
	delete(f, "ExpireTimeStart")
	delete(f, "ExpireTimeEnd")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeRenewInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeRenewInstancesResponseParams struct {
	// 实例汇总列表。
	InstanceList []*RenewInstance `json:"InstanceList,omitnil,omitempty" name:"InstanceList"`

	// 查询返回结果下一页的令牌。
	// 注意：此字段可能返回 null，表示取不到有效值。
	NextToken *string `json:"NextToken,omitnil,omitempty" name:"NextToken"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeRenewInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeRenewInstancesResponseParams `json:"Response"`
}

func (r *DescribeRenewInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeRenewInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSavingPlanResourceInfoRequestParams struct {
	// 数量，最大值为100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 购买开始时间，格式yyyy-MM-dd
	CreateStartDate *string `json:"CreateStartDate,omitnil,omitempty" name:"CreateStartDate"`

	// 购买结束时间，格式yyyy-MM-dd
	CreateEndDate *string `json:"CreateEndDate,omitnil,omitempty" name:"CreateEndDate"`
}

type DescribeSavingPlanResourceInfoRequest struct {
	*tchttp.BaseRequest
	
	// 数量，最大值为100
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 购买开始时间，格式yyyy-MM-dd
	CreateStartDate *string `json:"CreateStartDate,omitnil,omitempty" name:"CreateStartDate"`

	// 购买结束时间，格式yyyy-MM-dd
	CreateEndDate *string `json:"CreateEndDate,omitnil,omitempty" name:"CreateEndDate"`
}

func (r *DescribeSavingPlanResourceInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSavingPlanResourceInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "CreateStartDate")
	delete(f, "CreateEndDate")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSavingPlanResourceInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSavingPlanResourceInfoResponseParams struct {
	// 记录数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSavingPlanResourceInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSavingPlanResourceInfoResponseParams `json:"Response"`
}

func (r *DescribeSavingPlanResourceInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSavingPlanResourceInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTagListRequestParams struct {
	// 数量，最大值为1000
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，依次类推
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分账标签键，用作模糊搜索
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 标签类型，枚举值：0普通标签，1分账标签，用作筛选，不传获取全部标签键
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 排序方式，枚举值：asc排升序，desc排降序
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`
}

type DescribeTagListRequest struct {
	*tchttp.BaseRequest
	
	// 数量，最大值为1000
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 分页偏移量，Offset=0表示第一页，如果Limit=100，则Offset=100表示第二页，Offset=200表示第三页，依次类推
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分账标签键，用作模糊搜索
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 标签类型，枚举值：0普通标签，1分账标签，用作筛选，不传获取全部标签键
	Status *uint64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 排序方式，枚举值：asc排升序，desc排降序
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`
}

func (r *DescribeTagListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTagListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "TagKey")
	delete(f, "Status")
	delete(f, "OrderType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTagListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTagListResponseParams struct {
	// 总记录数
	RecordNum *uint64 `json:"RecordNum,omitnil,omitempty" name:"RecordNum"`

	// 标签信息
	Data []*TagDataInfo `json:"Data,omitnil,omitempty" name:"Data"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTagListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTagListResponseParams `json:"Response"`
}

func (r *DescribeTagListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTagListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVoucherInfoRequestParams struct {
	// <p>一页多少条数据，默认是20条，最大不超过1000</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>第多少页，默认是1</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>券状态：待使用：unUsed，已使用：used，已发货：delivered，已作废：cancel，已过期：overdue</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>代金券id</p>
	VoucherId *string `json:"VoucherId,omitnil,omitempty" name:"VoucherId"`

	// <p>代金券订单id</p>
	CodeId *string `json:"CodeId,omitnil,omitempty" name:"CodeId"`

	// <p>商品码</p>
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// <p>活动id</p>
	ActivityId *string `json:"ActivityId,omitnil,omitempty" name:"ActivityId"`

	// <p>代金券名称</p>
	VoucherName *string `json:"VoucherName,omitnil,omitempty" name:"VoucherName"`

	// <p>发放开始时间,例：2021-01-01</p>
	TimeFrom *string `json:"TimeFrom,omitnil,omitempty" name:"TimeFrom"`

	// <p>发放结束时间，例：2021-01-01</p>
	TimeTo *string `json:"TimeTo,omitnil,omitempty" name:"TimeTo"`

	// <p>指定排序字段：BeginTime开始时间、EndTime到期时间、CreateTime创建时间</p>
	SortField *string `json:"SortField,omitnil,omitempty" name:"SortField"`

	// <p>指定升序降序：desc、asc</p>
	SortOrder *string `json:"SortOrder,omitnil,omitempty" name:"SortOrder"`

	// <p>付费模式，postPay后付费/prePay预付费/riPay预留实例/&quot;&quot;或者&quot;*&quot;表示全部模式，如果payMode为&quot;&quot;或&quot;*&quot;，那么productCode与subProductCode必须传空</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>付费场景PayMode=postPay时：spotpay-竞价实例,&quot;settle account&quot;-普通后付费PayMode=prePay时：purchase-包年包月新购，renew-包年包月续费（自动续费），modify-包年包月配置变更(变配）PayMode=riPay时：oneOffFee-预留实例预付，hourlyFee-预留实例每小时扣费，*-支持全部付费场景</p>
	PayScene *string `json:"PayScene,omitnil,omitempty" name:"PayScene"`

	// <p>操作人，默认就是用户uin</p>
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// <p>代金券主类型 has_price 为有价现金券 no_price 为无价代金券</p>
	VoucherMainType *string `json:"VoucherMainType,omitnil,omitempty" name:"VoucherMainType"`

	// <p>代金券副类型 discount 为折扣券 deduct 为抵扣券</p>
	VoucherSubType *string `json:"VoucherSubType,omitnil,omitempty" name:"VoucherSubType"`

	// <p>券有效时间开始时间</p>
	StartTimeFrom *string `json:"StartTimeFrom,omitnil,omitempty" name:"StartTimeFrom"`

	// <p>券有效时间结束时间</p>
	StartTimeTo *string `json:"StartTimeTo,omitnil,omitempty" name:"StartTimeTo"`

	// <p>券失效时间开始时间</p>
	EndTimeFrom *string `json:"EndTimeFrom,omitnil,omitempty" name:"EndTimeFrom"`

	// <p>券失效时间结束时间</p>
	EndTimeTo *string `json:"EndTimeTo,omitnil,omitempty" name:"EndTimeTo"`

	// <p>发券时间开始时间</p>
	CreateTimeFrom *string `json:"CreateTimeFrom,omitnil,omitempty" name:"CreateTimeFrom"`

	// <p>发券时间结束时间</p>
	CreateTimeTo *string `json:"CreateTimeTo,omitnil,omitempty" name:"CreateTimeTo"`

	// <p>语言参数</p><p>默认值：zh</p><p>期望返回产品名称中文或其他语言，目前仅支持中文、英文；填&quot;zh&quot;或不填时返回中文，其他情况返回英文</p>
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`
}

type DescribeVoucherInfoRequest struct {
	*tchttp.BaseRequest
	
	// <p>一页多少条数据，默认是20条，最大不超过1000</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>第多少页，默认是1</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>券状态：待使用：unUsed，已使用：used，已发货：delivered，已作废：cancel，已过期：overdue</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>代金券id</p>
	VoucherId *string `json:"VoucherId,omitnil,omitempty" name:"VoucherId"`

	// <p>代金券订单id</p>
	CodeId *string `json:"CodeId,omitnil,omitempty" name:"CodeId"`

	// <p>商品码</p>
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// <p>活动id</p>
	ActivityId *string `json:"ActivityId,omitnil,omitempty" name:"ActivityId"`

	// <p>代金券名称</p>
	VoucherName *string `json:"VoucherName,omitnil,omitempty" name:"VoucherName"`

	// <p>发放开始时间,例：2021-01-01</p>
	TimeFrom *string `json:"TimeFrom,omitnil,omitempty" name:"TimeFrom"`

	// <p>发放结束时间，例：2021-01-01</p>
	TimeTo *string `json:"TimeTo,omitnil,omitempty" name:"TimeTo"`

	// <p>指定排序字段：BeginTime开始时间、EndTime到期时间、CreateTime创建时间</p>
	SortField *string `json:"SortField,omitnil,omitempty" name:"SortField"`

	// <p>指定升序降序：desc、asc</p>
	SortOrder *string `json:"SortOrder,omitnil,omitempty" name:"SortOrder"`

	// <p>付费模式，postPay后付费/prePay预付费/riPay预留实例/&quot;&quot;或者&quot;*&quot;表示全部模式，如果payMode为&quot;&quot;或&quot;*&quot;，那么productCode与subProductCode必须传空</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>付费场景PayMode=postPay时：spotpay-竞价实例,&quot;settle account&quot;-普通后付费PayMode=prePay时：purchase-包年包月新购，renew-包年包月续费（自动续费），modify-包年包月配置变更(变配）PayMode=riPay时：oneOffFee-预留实例预付，hourlyFee-预留实例每小时扣费，*-支持全部付费场景</p>
	PayScene *string `json:"PayScene,omitnil,omitempty" name:"PayScene"`

	// <p>操作人，默认就是用户uin</p>
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// <p>代金券主类型 has_price 为有价现金券 no_price 为无价代金券</p>
	VoucherMainType *string `json:"VoucherMainType,omitnil,omitempty" name:"VoucherMainType"`

	// <p>代金券副类型 discount 为折扣券 deduct 为抵扣券</p>
	VoucherSubType *string `json:"VoucherSubType,omitnil,omitempty" name:"VoucherSubType"`

	// <p>券有效时间开始时间</p>
	StartTimeFrom *string `json:"StartTimeFrom,omitnil,omitempty" name:"StartTimeFrom"`

	// <p>券有效时间结束时间</p>
	StartTimeTo *string `json:"StartTimeTo,omitnil,omitempty" name:"StartTimeTo"`

	// <p>券失效时间开始时间</p>
	EndTimeFrom *string `json:"EndTimeFrom,omitnil,omitempty" name:"EndTimeFrom"`

	// <p>券失效时间结束时间</p>
	EndTimeTo *string `json:"EndTimeTo,omitnil,omitempty" name:"EndTimeTo"`

	// <p>发券时间开始时间</p>
	CreateTimeFrom *string `json:"CreateTimeFrom,omitnil,omitempty" name:"CreateTimeFrom"`

	// <p>发券时间结束时间</p>
	CreateTimeTo *string `json:"CreateTimeTo,omitnil,omitempty" name:"CreateTimeTo"`

	// <p>语言参数</p><p>默认值：zh</p><p>期望返回产品名称中文或其他语言，目前仅支持中文、英文；填&quot;zh&quot;或不填时返回中文，其他情况返回英文</p>
	Lang *string `json:"Lang,omitnil,omitempty" name:"Lang"`
}

func (r *DescribeVoucherInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVoucherInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Status")
	delete(f, "VoucherId")
	delete(f, "CodeId")
	delete(f, "ProductCode")
	delete(f, "ActivityId")
	delete(f, "VoucherName")
	delete(f, "TimeFrom")
	delete(f, "TimeTo")
	delete(f, "SortField")
	delete(f, "SortOrder")
	delete(f, "PayMode")
	delete(f, "PayScene")
	delete(f, "Operator")
	delete(f, "VoucherMainType")
	delete(f, "VoucherSubType")
	delete(f, "StartTimeFrom")
	delete(f, "StartTimeTo")
	delete(f, "EndTimeFrom")
	delete(f, "EndTimeTo")
	delete(f, "CreateTimeFrom")
	delete(f, "CreateTimeTo")
	delete(f, "Lang")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVoucherInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVoucherInfoResponseParams struct {
	// <p>券总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>总余额（微分）</p>
	TotalBalance *int64 `json:"TotalBalance,omitnil,omitempty" name:"TotalBalance"`

	// <p>代金券相关信息</p>
	VoucherInfos []*VoucherInfos `json:"VoucherInfos,omitnil,omitempty" name:"VoucherInfos"`

	// <p>接口返回的金额字段单位</p><p>默认值：micro</p><p>金额单位：micro（微分）<br>代金券发放和使用按8位高精度处理，所以金额单位默认为micro（微分），如需CNY或USD请按以下公式换算<br>CNY：1 micro = 10⁻⁸ 元<br>USD：1 micro = 10⁻⁸ 美元</p>
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVoucherInfoResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVoucherInfoResponseParams `json:"Response"`
}

func (r *DescribeVoucherInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVoucherInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVoucherUsageDetailsRequestParams struct {
	// 一页多少条数据，默认是20条，最大不超过1000
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 第多少页，默认是1
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 代金券id
	VoucherId *string `json:"VoucherId,omitnil,omitempty" name:"VoucherId"`

	// 操作人，默认就是用户uin
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`
}

type DescribeVoucherUsageDetailsRequest struct {
	*tchttp.BaseRequest
	
	// 一页多少条数据，默认是20条，最大不超过1000
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 第多少页，默认是1
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 代金券id
	VoucherId *string `json:"VoucherId,omitnil,omitempty" name:"VoucherId"`

	// 操作人，默认就是用户uin
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`
}

func (r *DescribeVoucherUsageDetailsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVoucherUsageDetailsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "VoucherId")
	delete(f, "Operator")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeVoucherUsageDetailsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeVoucherUsageDetailsResponseParams struct {
	// 券总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 总已用金额（微分）
	TotalUsedAmount *int64 `json:"TotalUsedAmount,omitnil,omitempty" name:"TotalUsedAmount"`

	// 代金券使用记录细节
	UsageRecords []*UsageRecords `json:"UsageRecords,omitnil,omitempty" name:"UsageRecords"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeVoucherUsageDetailsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeVoucherUsageDetailsResponseParams `json:"Response"`
}

func (r *DescribeVoucherUsageDetailsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeVoucherUsageDetailsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DetailPoint struct {
	// 时间
	Time *string `json:"Time,omitnil,omitempty" name:"Time"`

	// 值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type DetailSet struct {
	// 域名
	Domain *string `json:"Domain,omitnil,omitempty" name:"Domain"`

	// <p>使用数据明细</p>
	DetailPoints []*DetailPoint `json:"DetailPoints,omitnil,omitempty" name:"DetailPoints"`

	// 实例ID
	InstanceID *string `json:"InstanceID,omitnil,omitempty" name:"InstanceID"`
}

type DistributionBillDetail struct {
	// 产品名称：用户所采购的各类云产品，例如：云服务器 CVM
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// 子产品名称：用户采购的具体产品细分类型，例如：云服务器 CVM-标准型 S1
	ProductCodeName *string `json:"ProductCodeName,omitnil,omitempty" name:"ProductCodeName"`

	// 计费模式：资源的计费模式，区分为包年包月和按量计费
	PayModeName *string `json:"PayModeName,omitnil,omitempty" name:"PayModeName"`

	// 项目名称：资源归属的项目，用户在控制台给资源自主分配项目，未分配则是默认项目
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// 地域：资源所属地域，如华南地区（广州）
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// 可用区：资源所属可用区，如广州三区
	ZoneName *string `json:"ZoneName,omitnil,omitempty" name:"ZoneName"`

	// 资源 ID：账单中出账对象 ID，不同产品因资源形态不同，资源内容不完全相同，如云服务器 CVM 为对应的实例 ID
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// 资源别名：用户在控制台为资源设置的名称，如果未设置，则默认为空
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// 交易类型，如包年包月新购、包年包月续费、按量计费扣费等类型
	ActionTypeName *string `json:"ActionTypeName,omitnil,omitempty" name:"ActionTypeName"`

	// 订单ID：包年包月计费模式下订购的订单号
	OrderId *string `json:"OrderId,omitnil,omitempty" name:"OrderId"`

	// 交易ID：结算扣费单号
	BillId *string `json:"BillId,omitnil,omitempty" name:"BillId"`

	// 扣费时间：结算扣费时间
	PayTime *string `json:"PayTime,omitnil,omitempty" name:"PayTime"`

	// 开始使用时间：产品服务开始使用时间
	FeeBeginTime *string `json:"FeeBeginTime,omitnil,omitempty" name:"FeeBeginTime"`

	// 结束使用时间：产品服务结束使用时间
	FeeEndTime *string `json:"FeeEndTime,omitnil,omitempty" name:"FeeEndTime"`

	// 组件列表
	ComponentSet []*BillDetailComponent `json:"ComponentSet,omitnil,omitempty" name:"ComponentSet"`

	// 使用者UIN：实际使用资源的账号 ID
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// 操作者UIN：操作者账号 ID（预付费资源下单或后付费操作开通资源账号的 ID 或者角色 ID ）
	OperateUin *string `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// <p>标签信息</p>
	Tags []*BillTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 产品编码
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// 子产品编码
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 交易类型编码
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// 地域ID
	RegionId *string `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// 项目ID
	ProjectId *int64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>价格属性：该组件除单价、时长外的其他影响折扣定价的属性信息</p>
	PriceInfo []*string `json:"PriceInfo,omitnil,omitempty" name:"PriceInfo"`

	// 关联交易单据ID：和本笔交易关联单据 ID，如，冲销订单，记录原订单、重结订单，退费单记录对应的原购买订单号
	AssociatedOrder *BillDetailAssociatedOrder `json:"AssociatedOrder,omitnil,omitempty" name:"AssociatedOrder"`

	// 计算说明：特殊交易类型计费结算的详细计算说明，如退费及变配
	Formula *string `json:"Formula,omitnil,omitempty" name:"Formula"`

	// 计费规则：各产品详细的计费规则官网说明链接
	FormulaUrl *string `json:"FormulaUrl,omitnil,omitempty" name:"FormulaUrl"`

	// 账单归属月
	BillMonth *string `json:"BillMonth,omitnil,omitempty" name:"BillMonth"`

	// 账单归属日
	BillDay *string `json:"BillDay,omitnil,omitempty" name:"BillDay"`
}

type ExcludedProducts struct {
	// 不适用商品名称
	GoodsName *string `json:"GoodsName,omitnil,omitempty" name:"GoodsName"`

	// postPay后付费/prePay预付费/riPay预留实例/空字符串或者"*"表示全部模式。
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`
}

type GatherResourceSummary struct {
	// <p>支付者 UIN：支付者的账号 ID，账号 ID 是用户在腾讯云的唯一账号标识</p>
	PayerUin *string `json:"PayerUin,omitnil,omitempty" name:"PayerUin"`

	// <p>使用者 UIN：实际使用资源的账号 ID</p>
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// <p>操作者 UIN：操作者账号 ID（预付费资源下单或后付费操作开通资源账号的ID或者角色 ID）</p>
	OperateUin *string `json:"OperateUin,omitnil,omitempty" name:"OperateUin"`

	// <p>实例类型编码</p>
	InstanceType *string `json:"InstanceType,omitnil,omitempty" name:"InstanceType"`

	// <p>实例类型：购买的产品服务对应的实例类型，包括资源包、RI、SP、竞价实例。常规实例默认展示“-”</p>
	InstanceTypeName *string `json:"InstanceTypeName,omitnil,omitempty" name:"InstanceTypeName"`

	// <p>资源ID：不同产品因资源形态不同，资源内容不完全相同，如云服务器 CVM 为对应的实例 ID； 若该产品被分拆，则展示产品分拆后的分拆项 ID，如 COS 桶 ID，CDN 域名</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>实例名称：用户在控制台为资源设置的名称，如未设置默认为空；若该产品被分拆，则展示分拆产品分拆后的分拆项资源别名</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>分账单元唯一标识</p>
	TreeNodeUniqKey *string `json:"TreeNodeUniqKey,omitnil,omitempty" name:"TreeNodeUniqKey"`

	// <p>分账单元名称</p>
	TreeNodeUniqKeyName *string `json:"TreeNodeUniqKeyName,omitnil,omitempty" name:"TreeNodeUniqKeyName"`

	// <p>资源命中公摊规则ID</p>
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>资源命中公摊规则名称</p>
	RuleName *string `json:"RuleName,omitnil,omitempty" name:"RuleName"`

	// <p>产品编码</p>
	BusinessCode *string `json:"BusinessCode,omitnil,omitempty" name:"BusinessCode"`

	// <p>产品名称：用户所采购的各类云产品</p>
	BusinessCodeName *string `json:"BusinessCodeName,omitnil,omitempty" name:"BusinessCodeName"`

	// <p>组件名称编码</p>
	ItemCode *string `json:"ItemCode,omitnil,omitempty" name:"ItemCode"`

	// <p>组件名称：用户购买的产品或服务，所包含的具体组件</p>
	ItemCodeName *string `json:"ItemCodeName,omitnil,omitempty" name:"ItemCodeName"`

	// <p>地域ID</p>
	RegionId *uint64 `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// <p>地域名称：资源所属地域</p>
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// <p>分账标签：资源绑定的标签</p>
	Tag []*BillTag `json:"Tag,omitnil,omitempty" name:"Tag"`

	// <p>优惠后总价：优惠后总价 =（原价 - 预留实例抵扣原价 - 节省计划抵扣原价）* 折扣率</p>
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// <p>现金账户支出(元)：通过现金账户支付的金额</p>
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// <p>代金券支出(元)：使用各类优惠券（如代金券、现金券等）支付的金额</p>
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// <p>赠送账户支出(元)：使用赠送金支付的金额</p>
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// <p>分成账户支出(元)：通过分成金账户支付的金额</p>
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// <p>费用归集类型：费用来源类型，分摊、归集、未分配<br>0 - 分摊<br>1 - 归集<br>-1 - 未分配</p>
	AllocationType *int64 `json:"AllocationType,omitnil,omitempty" name:"AllocationType"`

	// <p>当前归属单元信息</p>
	BelongTreeNodeUniqKey *AllocationTreeNode `json:"BelongTreeNodeUniqKey,omitnil,omitempty" name:"BelongTreeNodeUniqKey"`

	// <p>当前资源命中公摊规则信息</p>
	BelongRule *AllocationRule `json:"BelongRule,omitnil,omitempty" name:"BelongRule"`

	// <p>其它归属单元信息</p>
	OtherTreeNodeUniqKeys []*AllocationTreeNode `json:"OtherTreeNodeUniqKeys,omitnil,omitempty" name:"OtherTreeNodeUniqKeys"`

	// <p>其他命中规则信息</p>
	OtherRules []*AllocationRule `json:"OtherRules,omitnil,omitempty" name:"OtherRules"`

	// <p>项目ID</p>
	ProjectId *uint64 `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// <p>项目名称：资源归属的项目，用户在控制台给资源自主分配项目，未分配则是默认项目</p>
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// <p>子产品编码</p>
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// <p>子产品名称：用户采购的具体产品细分类型</p>
	ProductCodeName *string `json:"ProductCodeName,omitnil,omitempty" name:"ProductCodeName"`

	// <p>计费模式编码</p>
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// <p>计费模式：资源的计费模式，区分为包年包月和按量计费</p>
	PayModeName *string `json:"PayModeName,omitnil,omitempty" name:"PayModeName"`

	// <p>交易类型编码</p>
	ActionType *string `json:"ActionType,omitnil,omitempty" name:"ActionType"`

	// <p>交易类型：明细交易类型</p>
	ActionTypeName *string `json:"ActionTypeName,omitnil,omitempty" name:"ActionTypeName"`

	// <p>分拆项 ID：涉及分拆产品的分拆后的分拆项 ID，如 COS 桶 ID，CDN 域名</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: SplitItemId is deprecated.
	SplitItemId *string `json:"SplitItemId,omitnil,omitempty" name:"SplitItemId"`

	// <p>分拆项名称：涉及分拆产品的分拆后的分拆项</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: SplitItemName is deprecated.
	SplitItemName *string `json:"SplitItemName,omitnil,omitempty" name:"SplitItemName"`

	// <p>归集方式</p><p>枚举值：</p><ul><li>0： 未归集</li><li>1： 自动命中</li><li>2： 手动分配待生效</li><li>3： 手动分配已生效</li></ul>
	EffectiveMode *string `json:"EffectiveMode,omitnil,omitempty" name:"EffectiveMode"`
}

type GatherRuleSummary struct {
	// 分账规则表达式
	RuleDetail *AllocationRuleExpression `json:"RuleDetail,omitnil,omitempty" name:"RuleDetail"`
}

type JsonObject struct {
	// key值
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// value值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type ModifyAccountWarningRequestParams struct {
	// 余额阈值（单位：国内分、国际美分）
	Threshold *uint64 `json:"Threshold,omitnil,omitempty" name:"Threshold"`

	// 是否开启余额告警 1 开启 0 关闭
	Open *uint64 `json:"Open,omitnil,omitempty" name:"Open"`
}

type ModifyAccountWarningRequest struct {
	*tchttp.BaseRequest
	
	// 余额阈值（单位：国内分、国际美分）
	Threshold *uint64 `json:"Threshold,omitnil,omitempty" name:"Threshold"`

	// 是否开启余额告警 1 开启 0 关闭
	Open *uint64 `json:"Open,omitnil,omitempty" name:"Open"`
}

func (r *ModifyAccountWarningRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAccountWarningRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Threshold")
	delete(f, "Open")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAccountWarningRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAccountWarningResponseParams struct {
	// 余额阈值（单位：国内分、国际美分）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Threshold *string `json:"Threshold,omitnil,omitempty" name:"Threshold"`

	// 是否开启余额告警 1 开启 0 关闭
	// 注意：此字段可能返回 null，表示取不到有效值。
	Open *string `json:"Open,omitnil,omitempty" name:"Open"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAccountWarningResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAccountWarningResponseParams `json:"Response"`
}

func (r *ModifyAccountWarningResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAccountWarningResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAllocationRuleRequestParams struct {
	// <p>所编辑公摊规则ID</p>
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>编辑后公摊规则名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>公摊策略类型，枚举值如下： 1 - 自定义分摊占比 2 - 等比分摊 3 - 按占比分摊</p>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>编辑后公摊规则表达式</p>
	RuleDetail *AllocationRuleExpression `json:"RuleDetail,omitnil,omitempty" name:"RuleDetail"`

	// <p>编辑后公摊比例表达式</p>
	RatioDetail []*AllocationRationExpression `json:"RatioDetail,omitnil,omitempty" name:"RatioDetail"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type ModifyAllocationRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>所编辑公摊规则ID</p>
	RuleId *uint64 `json:"RuleId,omitnil,omitempty" name:"RuleId"`

	// <p>编辑后公摊规则名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>公摊策略类型，枚举值如下： 1 - 自定义分摊占比 2 - 等比分摊 3 - 按占比分摊</p>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>编辑后公摊规则表达式</p>
	RuleDetail *AllocationRuleExpression `json:"RuleDetail,omitnil,omitempty" name:"RuleDetail"`

	// <p>编辑后公摊比例表达式</p>
	RatioDetail []*AllocationRationExpression `json:"RatioDetail,omitnil,omitempty" name:"RatioDetail"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *ModifyAllocationRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAllocationRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "RuleId")
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "RuleDetail")
	delete(f, "RatioDetail")
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAllocationRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAllocationRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAllocationRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAllocationRuleResponseParams `json:"Response"`
}

func (r *ModifyAllocationRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAllocationRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAllocationUnitRequestParams struct {
	// <p>所修改分账单元ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>修改后分账单元名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>修改后分账单元源组织名称</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>修改后分账单元源组织ID</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>分账单元备注说明</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type ModifyAllocationUnitRequest struct {
	*tchttp.BaseRequest
	
	// <p>所修改分账单元ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>修改后分账单元名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>修改后分账单元源组织名称</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>修改后分账单元源组织ID</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>分账单元备注说明</p>
	Remark *string `json:"Remark,omitnil,omitempty" name:"Remark"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *ModifyAllocationUnitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAllocationUnitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "Name")
	delete(f, "SourceName")
	delete(f, "SourceId")
	delete(f, "Remark")
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAllocationUnitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAllocationUnitResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAllocationUnitResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAllocationUnitResponseParams `json:"Response"`
}

func (r *ModifyAllocationUnitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAllocationUnitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBudgetRequestParams struct {
	// 预算项目id
	BudgetId *string `json:"BudgetId,omitnil,omitempty" name:"BudgetId"`

	// 预算名称
	BudgetName *string `json:"BudgetName,omitnil,omitempty" name:"BudgetName"`

	// DAY 天，MONTH 月度，QUARTER 季度 ，YEAR 年度
	CycleType *string `json:"CycleType,omitnil,omitempty" name:"CycleType"`

	// 有效期起始时间 2025-01-01
	PeriodBegin *string `json:"PeriodBegin,omitnil,omitempty" name:"PeriodBegin"`

	// 有效期结束时间  2025-12-01
	PeriodEnd *string `json:"PeriodEnd,omitnil,omitempty" name:"PeriodEnd"`

	// FIX 固定值，CYCLE 不同值
	PlanType *string `json:"PlanType,omitnil,omitempty" name:"PlanType"`

	// <p>预算值额度，单位：元</p><p>预算计划类型固定预算时设为定值；预算计划类型为CYCLE(计划预算)时传[{&quot;dateDesc&quot;:&quot;2025-07&quot;,&quot;quota&quot;:&quot;1000&quot;},{&quot;dateDesc&quot;:&quot;2025-08&quot;,&quot;quota&quot;:&quot;2000&quot;}]</p>
	BudgetQuota *string `json:"BudgetQuota,omitnil,omitempty" name:"BudgetQuota"`

	// BILL  系统账单，CONSUMPTION  消耗账单
	BillType *string `json:"BillType,omitnil,omitempty" name:"BillType"`

	// COST 原价，REAL_COST 实际费用，CASH 现金，INCENTIVE 赠送金，VOUCHER 代金券，TRANSFER 分成金，TAX 税，AMOUNT_BEFORE_TAX 现金支付(税前)
	FeeType *string `json:"FeeType,omitnil,omitempty" name:"FeeType"`

	// 阈值提醒
	WarnJson []*BudgetWarn `json:"WarnJson,omitnil,omitempty" name:"WarnJson"`

	// 预算备注
	BudgetNote *string `json:"BudgetNote,omitnil,omitempty" name:"BudgetNote"`

	// 预算维度范围条件
	DimensionsRange *BudgetConditionsForm `json:"DimensionsRange,omitnil,omitempty" name:"DimensionsRange"`

	// 波动提醒
	WaveThresholdJson []*WaveThresholdForm `json:"WaveThresholdJson,omitnil,omitempty" name:"WaveThresholdJson"`
}

type ModifyBudgetRequest struct {
	*tchttp.BaseRequest
	
	// 预算项目id
	BudgetId *string `json:"BudgetId,omitnil,omitempty" name:"BudgetId"`

	// 预算名称
	BudgetName *string `json:"BudgetName,omitnil,omitempty" name:"BudgetName"`

	// DAY 天，MONTH 月度，QUARTER 季度 ，YEAR 年度
	CycleType *string `json:"CycleType,omitnil,omitempty" name:"CycleType"`

	// 有效期起始时间 2025-01-01
	PeriodBegin *string `json:"PeriodBegin,omitnil,omitempty" name:"PeriodBegin"`

	// 有效期结束时间  2025-12-01
	PeriodEnd *string `json:"PeriodEnd,omitnil,omitempty" name:"PeriodEnd"`

	// FIX 固定值，CYCLE 不同值
	PlanType *string `json:"PlanType,omitnil,omitempty" name:"PlanType"`

	// <p>预算值额度，单位：元</p><p>预算计划类型固定预算时设为定值；预算计划类型为CYCLE(计划预算)时传[{&quot;dateDesc&quot;:&quot;2025-07&quot;,&quot;quota&quot;:&quot;1000&quot;},{&quot;dateDesc&quot;:&quot;2025-08&quot;,&quot;quota&quot;:&quot;2000&quot;}]</p>
	BudgetQuota *string `json:"BudgetQuota,omitnil,omitempty" name:"BudgetQuota"`

	// BILL  系统账单，CONSUMPTION  消耗账单
	BillType *string `json:"BillType,omitnil,omitempty" name:"BillType"`

	// COST 原价，REAL_COST 实际费用，CASH 现金，INCENTIVE 赠送金，VOUCHER 代金券，TRANSFER 分成金，TAX 税，AMOUNT_BEFORE_TAX 现金支付(税前)
	FeeType *string `json:"FeeType,omitnil,omitempty" name:"FeeType"`

	// 阈值提醒
	WarnJson []*BudgetWarn `json:"WarnJson,omitnil,omitempty" name:"WarnJson"`

	// 预算备注
	BudgetNote *string `json:"BudgetNote,omitnil,omitempty" name:"BudgetNote"`

	// 预算维度范围条件
	DimensionsRange *BudgetConditionsForm `json:"DimensionsRange,omitnil,omitempty" name:"DimensionsRange"`

	// 波动提醒
	WaveThresholdJson []*WaveThresholdForm `json:"WaveThresholdJson,omitnil,omitempty" name:"WaveThresholdJson"`
}

func (r *ModifyBudgetRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBudgetRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BudgetId")
	delete(f, "BudgetName")
	delete(f, "CycleType")
	delete(f, "PeriodBegin")
	delete(f, "PeriodEnd")
	delete(f, "PlanType")
	delete(f, "BudgetQuota")
	delete(f, "BillType")
	delete(f, "FeeType")
	delete(f, "WarnJson")
	delete(f, "BudgetNote")
	delete(f, "DimensionsRange")
	delete(f, "WaveThresholdJson")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyBudgetRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyBudgetResponseParams struct {
	// 更新预算返回信息
	Data *BudgetInfoApiResponse `json:"Data,omitnil,omitempty" name:"Data"`

	// <p>更新预算结果信息提示</p><p>成功时返回 update success</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 返回码
	Code *int64 `json:"Code,omitnil,omitempty" name:"Code"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyBudgetResponse struct {
	*tchttp.BaseResponse
	Response *ModifyBudgetResponseParams `json:"Response"`
}

func (r *ModifyBudgetResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyBudgetResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGatherRuleRequestParams struct {
	// <p>所编辑归集规则ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>所编辑分账规则详情</p>
	RuleDetail *AllocationRuleExpression `json:"RuleDetail,omitnil,omitempty" name:"RuleDetail"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

type ModifyGatherRuleRequest struct {
	*tchttp.BaseRequest
	
	// <p>所编辑归集规则ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>所编辑分账规则详情</p>
	RuleDetail *AllocationRuleExpression `json:"RuleDetail,omitnil,omitempty" name:"RuleDetail"`

	// <p>月份，不传默认当前月</p>
	Month *string `json:"Month,omitnil,omitempty" name:"Month"`
}

func (r *ModifyGatherRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGatherRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Id")
	delete(f, "RuleDetail")
	delete(f, "Month")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGatherRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGatherRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGatherRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGatherRuleResponseParams `json:"Response"`
}

func (r *ModifyGatherRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGatherRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type OperateRsp struct {
	// 实例维度操作失败code码
	// 注意：此字段可能返回 null，表示取不到有效值。
	Code *int64 `json:"Code,omitnil,omitempty" name:"Code"`

	// 资源操作失败原因
	// 注意：此字段可能返回 null，表示取不到有效值。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`

	// 实例ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type OrderDto struct {
	// 字段
	// 注意：此字段可能返回 null，表示取不到有效值。
	Column *string `json:"Column,omitnil,omitempty" name:"Column"`

	// 是否升序
	// 注意：此字段可能返回 null，表示取不到有效值。
	Asc *bool `json:"Asc,omitnil,omitempty" name:"Asc"`
}

// Predefined struct for user
type PayDealsRequestParams struct {
	// 需要支付的一个或者多个子订单号，与BigDealIds字段两者必须且仅传一个参数
	OrderIds []*string `json:"OrderIds,omitnil,omitempty" name:"OrderIds"`

	// 是否自动使用代金券,1:是,0否,默认0
	AutoVoucher *int64 `json:"AutoVoucher,omitnil,omitempty" name:"AutoVoucher"`

	// 代金券ID列表,目前仅支持指定一张代金券
	VoucherIds []*string `json:"VoucherIds,omitnil,omitempty" name:"VoucherIds"`

	// 需要支付的一个或者多个大订单号，与OrderIds字段两者必须且仅传一个参数
	BigDealIds []*string `json:"BigDealIds,omitnil,omitempty" name:"BigDealIds"`

	// 0非代理，1代理商代付，3集团代理，4代理商为代客下产品级代付单，默认0
	AgentPay *int64 `json:"AgentPay,omitnil,omitempty" name:"AgentPay"`

	// 推荐者，用于返利
	CpsUin *string `json:"CpsUin,omitnil,omitempty" name:"CpsUin"`
}

type PayDealsRequest struct {
	*tchttp.BaseRequest
	
	// 需要支付的一个或者多个子订单号，与BigDealIds字段两者必须且仅传一个参数
	OrderIds []*string `json:"OrderIds,omitnil,omitempty" name:"OrderIds"`

	// 是否自动使用代金券,1:是,0否,默认0
	AutoVoucher *int64 `json:"AutoVoucher,omitnil,omitempty" name:"AutoVoucher"`

	// 代金券ID列表,目前仅支持指定一张代金券
	VoucherIds []*string `json:"VoucherIds,omitnil,omitempty" name:"VoucherIds"`

	// 需要支付的一个或者多个大订单号，与OrderIds字段两者必须且仅传一个参数
	BigDealIds []*string `json:"BigDealIds,omitnil,omitempty" name:"BigDealIds"`

	// 0非代理，1代理商代付，3集团代理，4代理商为代客下产品级代付单，默认0
	AgentPay *int64 `json:"AgentPay,omitnil,omitempty" name:"AgentPay"`

	// 推荐者，用于返利
	CpsUin *string `json:"CpsUin,omitnil,omitempty" name:"CpsUin"`
}

func (r *PayDealsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PayDealsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "OrderIds")
	delete(f, "AutoVoucher")
	delete(f, "VoucherIds")
	delete(f, "BigDealIds")
	delete(f, "AgentPay")
	delete(f, "CpsUin")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PayDealsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PayDealsResponseParams struct {
	// 此次操作支付成功的子订单号数组
	OrderIds []*string `json:"OrderIds,omitnil,omitempty" name:"OrderIds"`

	// 此次操作支付成功的资源Id数组
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 此次操作支付成功的大订单号数组
	BigDealIds []*string `json:"BigDealIds,omitnil,omitempty" name:"BigDealIds"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PayDealsResponse struct {
	*tchttp.BaseResponse
	Response *PayDealsResponseParams `json:"Response"`
}

func (r *PayDealsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PayDealsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type PayModeSummaryOverviewItem struct {
	// 计费模式编码
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 计费模式：区分为包年包月和按量计费
	PayModeName *string `json:"PayModeName,omitnil,omitempty" name:"PayModeName"`

	// 费用所占百分比，两位小数
	RealTotalCostRatio *string `json:"RealTotalCostRatio,omitnil,omitempty" name:"RealTotalCostRatio"`

	// 优惠后总价
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 现金账户支出：通过现金账户支付的金额
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// 赠送账户支出：使用赠送金支付的金额
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// 优惠券支出：使用各类优惠券（如代金券、现金券等）支付的金额
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// 分成金账户支出：通过分成金账户支付的金额
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// 原价，单位为元。TotalCost字段自账单3.0（即2021-05）之后开始生效，账单3.0之前返回"-"。合同价的情况下，TotalCost字段与官网价格存在差异，也返回“-”。
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`

	// 按交易类型汇总消费详情
	Detail []*ActionSummaryOverviewItem `json:"Detail,omitnil,omitempty" name:"Detail"`
}

type ProductInfo struct {
	// 商品详情名称标识
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 商品详情
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type ProjectSummaryOverviewItem struct {
	// 项目ID
	ProjectId *string `json:"ProjectId,omitnil,omitempty" name:"ProjectId"`

	// 项目名称：资源归属的项目，用户在控制台给资源自主分配项目，未分配则是默认项目
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// 费用所占百分比，两位小数
	RealTotalCostRatio *string `json:"RealTotalCostRatio,omitnil,omitempty" name:"RealTotalCostRatio"`

	// 优惠后总价
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 现金账户支出：通过现金账户支付的金额
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// 赠送账户支出：使用赠送金支付的金额
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// 优惠券支出：使用各类优惠券（如代金券、现金券等）支付的金额
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// 分成金账户支出：通过分成金账户支付的金额
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// 账单月份，格式2019-08
	BillMonth *string `json:"BillMonth,omitnil,omitempty" name:"BillMonth"`

	// 原价，单位为元。TotalCost字段自账单3.0（即2021-05）之后开始生效，账单3.0之前返回"-"。合同价的情况下，TotalCost字段与官网价格存在差异，也返回“-”。
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`
}

// Predefined struct for user
type RefundInstanceRequestParams struct {
	// ClientToken是一个由客户端生成的唯一的、区分大小写、不超过64个ASCII字符的字符串。例如，ClientToken=123e4567-e89b-12d3-a456-42665544****。
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// 产品一层code
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 产品二层code
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 地域code
	RegionCode *string `json:"RegionCode,omitnil,omitempty" name:"RegionCode"`
}

type RefundInstanceRequest struct {
	*tchttp.BaseRequest
	
	// ClientToken是一个由客户端生成的唯一的、区分大小写、不超过64个ASCII字符的字符串。例如，ClientToken=123e4567-e89b-12d3-a456-42665544****。
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// 产品一层code
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 产品二层code
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 地域code
	RegionCode *string `json:"RegionCode,omitnil,omitempty" name:"RegionCode"`
}

func (r *RefundInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RefundInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClientToken")
	delete(f, "ProductCode")
	delete(f, "SubProductCode")
	delete(f, "InstanceId")
	delete(f, "RegionCode")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RefundInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RefundInstanceResponseParams struct {
	// 订单号列表
	OrderIdList []*string `json:"OrderIdList,omitnil,omitempty" name:"OrderIdList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RefundInstanceResponse struct {
	*tchttp.BaseResponse
	Response *RefundInstanceResponseParams `json:"Response"`
}

func (r *RefundInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RefundInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RegionSummaryOverviewItem struct {
	// 地域ID
	RegionId *string `json:"RegionId,omitnil,omitempty" name:"RegionId"`

	// 地域名称：资源所属地域，例如华南地区（广州）
	RegionName *string `json:"RegionName,omitnil,omitempty" name:"RegionName"`

	// 费用所占百分比，两位小数
	RealTotalCostRatio *string `json:"RealTotalCostRatio,omitnil,omitempty" name:"RealTotalCostRatio"`

	// 优惠后总价
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 现金账户支出：通过现金账户支付的金额
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// 赠送账户支出：使用赠送金支付的金额
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// 优惠券支出：使用各类优惠券（如代金券、现金券等）支付的金额
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// 分成金账户支出：通过分成金账户支付的金额
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// 账单月份，格式2019-08
	BillMonth *string `json:"BillMonth,omitnil,omitempty" name:"BillMonth"`

	// 原价，单位为元。TotalCost字段自账单3.0（即2021-05）之后开始生效，账单3.0之前返回"-"。合同价的情况下，TotalCost字段与官网价格存在差异，也返回“-”。
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`
}

type RenewInstance struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 产品编码
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 子产品编码
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// 地域编码
	// 注意：此字段可能返回 null，表示取不到有效值。
	RegionCode *string `json:"RegionCode,omitnil,omitempty" name:"RegionCode"`

	// 实例状态：
	// NORMAL 正常，
	// ISOLATED 已隔离
	// 注意：此字段可能返回 null，表示取不到有效值。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 续费标识：
	// NOTIFY_AND_MANUAL_RENEW 手动续费，
	// NOTIFY_AND_AUTO_RENEW 自动续费，
	// DISABLE_NOTIFY_AND_MANUAL_RENEW 到期不续
	// 注意：此字段可能返回 null，表示取不到有效值。
	RenewFlag *string `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 实例到期时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// 实例别名：用户在控制台为实例设置的名称，如果未设置，则默认为空
	// 注意：此字段可能返回 null，表示取不到有效值。
	InstanceName *string `json:"InstanceName,omitnil,omitempty" name:"InstanceName"`

	// 产品名称：用户所采购的各类云产品，例如：云服务器 CVM
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// 项目名称：实例归属的项目，用户在控制台给实例自主分配项目，未分配则是默认项目
	// 注意：此字段可能返回 null，表示取不到有效值。
	ProjectName *string `json:"ProjectName,omitnil,omitempty" name:"ProjectName"`

	// 自动续费周期长度
	// 注意：此字段可能返回 null，表示取不到有效值。
	RenewPeriod *uint64 `json:"RenewPeriod,omitnil,omitempty" name:"RenewPeriod"`

	// 自动续费周期单位：y 年，m 月
	// 注意：此字段可能返回 null，表示取不到有效值。
	RenewPeriodUnit *string `json:"RenewPeriodUnit,omitnil,omitempty" name:"RenewPeriodUnit"`
}

// Predefined struct for user
type RenewInstanceRequestParams struct {
	// ClientToken是一个由客户端生成的唯一的、区分大小写、不超过64个ASCII字符的字符串。例如，ClientToken=123e4567-e89b-12d3-a456-42665544****。
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// 产品一层code
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 产品二层code
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// 地域code
	RegionCode *string `json:"RegionCode,omitnil,omitempty" name:"RegionCode"`

	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 手动续费时长，取值上限：36，默认取值1
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 手动续费时长单位，取值：m：按月续费，y：按年续费，默认取值m
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`
}

type RenewInstanceRequest struct {
	*tchttp.BaseRequest
	
	// ClientToken是一个由客户端生成的唯一的、区分大小写、不超过64个ASCII字符的字符串。例如，ClientToken=123e4567-e89b-12d3-a456-42665544****。
	ClientToken *string `json:"ClientToken,omitnil,omitempty" name:"ClientToken"`

	// 产品一层code
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 产品二层code
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// 地域code
	RegionCode *string `json:"RegionCode,omitnil,omitempty" name:"RegionCode"`

	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 手动续费时长，取值上限：36，默认取值1
	Period *int64 `json:"Period,omitnil,omitempty" name:"Period"`

	// 手动续费时长单位，取值：m：按月续费，y：按年续费，默认取值m
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`
}

func (r *RenewInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RenewInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ClientToken")
	delete(f, "ProductCode")
	delete(f, "SubProductCode")
	delete(f, "RegionCode")
	delete(f, "InstanceId")
	delete(f, "Period")
	delete(f, "PeriodUnit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RenewInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RenewInstanceResponseParams struct {
	// 订单号列表
	OrderIdList []*string `json:"OrderIdList,omitnil,omitempty" name:"OrderIdList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RenewInstanceResponse struct {
	*tchttp.BaseResponse
	Response *RenewInstanceResponseParams `json:"Response"`
}

func (r *RenewInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RenewInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SetRenewalRequestParams struct {
	// 产品编码。
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 地域编码。
	RegionCode *string `json:"RegionCode,omitnil,omitempty" name:"RegionCode"`

	// 实例ID，仅支持指定一个。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 续费标识。枚举值如下：
	// NOTIFY_AND_MANUAL_RENEW：手动续费
	// NOTIFY_AND_AUTO_RENEW：自动续费
	// DISABLE_NOTIFY_AND_MANUAL_RENEW：到期不续
	RenewFlag *string `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 自动续费周期长度，不填写时默认按产品侧设置的默认值
	// 如果是月，支持：1-11
	// 如果是年，支持：1-5
	// 实际按产品侧支持的范围为主
	RenewPeriod *string `json:"RenewPeriod,omitnil,omitempty" name:"RenewPeriod"`

	// 自动续费周期单位，不填写时默认按产品侧设置的默认值
	// y 年，m 月
	// 实际按产品侧支持的范围为主
	RenewPeriodUnit *string `json:"RenewPeriodUnit,omitnil,omitempty" name:"RenewPeriodUnit"`
}

type SetRenewalRequest struct {
	*tchttp.BaseRequest
	
	// 产品编码。
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 地域编码。
	RegionCode *string `json:"RegionCode,omitnil,omitempty" name:"RegionCode"`

	// 实例ID，仅支持指定一个。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 续费标识。枚举值如下：
	// NOTIFY_AND_MANUAL_RENEW：手动续费
	// NOTIFY_AND_AUTO_RENEW：自动续费
	// DISABLE_NOTIFY_AND_MANUAL_RENEW：到期不续
	RenewFlag *string `json:"RenewFlag,omitnil,omitempty" name:"RenewFlag"`

	// 自动续费周期长度，不填写时默认按产品侧设置的默认值
	// 如果是月，支持：1-11
	// 如果是年，支持：1-5
	// 实际按产品侧支持的范围为主
	RenewPeriod *string `json:"RenewPeriod,omitnil,omitempty" name:"RenewPeriod"`

	// 自动续费周期单位，不填写时默认按产品侧设置的默认值
	// y 年，m 月
	// 实际按产品侧支持的范围为主
	RenewPeriodUnit *string `json:"RenewPeriodUnit,omitnil,omitempty" name:"RenewPeriodUnit"`
}

func (r *SetRenewalRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SetRenewalRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProductCode")
	delete(f, "RegionCode")
	delete(f, "InstanceId")
	delete(f, "RenewFlag")
	delete(f, "RenewPeriod")
	delete(f, "RenewPeriodUnit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SetRenewalRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SetRenewalResponseParams struct {
	// 操作失败时的实例列表。
	InstanceList []*OperateRsp `json:"InstanceList,omitnil,omitempty" name:"InstanceList"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SetRenewalResponse struct {
	*tchttp.BaseResponse
	Response *SetRenewalResponseParams `json:"Response"`
}

func (r *SetRenewalResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SetRenewalResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SummaryDetail struct {
	// 账单维度编码
	GroupKey *string `json:"GroupKey,omitnil,omitempty" name:"GroupKey"`

	// 账单维度值
	GroupValue *string `json:"GroupValue,omitnil,omitempty" name:"GroupValue"`

	// 原价，单位为元。TotalCost字段自账单3.0（即2021-05）之后开始生效，账单3.0之前返回"-"。合同价的情况下，TotalCost字段与官网价格存在差异，也返回“-”。
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`

	// 优惠后总价
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 现金账户支出：通过现金账户支付的金额
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// 赠送账户支出：使用赠送金支付的金额
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// 优惠券支出：使用各类优惠券（如代金券、现金券等）支付的金额
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// 分成金账户支出：通过分成金账户支付的金额
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// 产品汇总信息
	Business []*BusinessSummaryInfo `json:"Business,omitnil,omitempty" name:"Business"`
}

type SummaryTotal struct {
	// 优惠后总价
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 原价，单位为元。TotalCost字段自账单3.0（即2021-05）之后开始生效，账单3.0之前返回"-"。合同价的情况下，TotalCost字段与官网价格存在差异，也返回“-”。
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`
}

type TagDataInfo struct {
	// 分账标签键
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 标签类型，0普通标签，1分账标签
	Status *int64 `json:"Status,omitnil,omitempty" name:"Status"`

	// 设置分账标签时间，普通标签不返回
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type TagSummaryOverviewItem struct {
	// 标签值
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`

	// 费用所占百分比，两位小数
	RealTotalCostRatio *string `json:"RealTotalCostRatio,omitnil,omitempty" name:"RealTotalCostRatio"`

	// 优惠后总价
	RealTotalCost *string `json:"RealTotalCost,omitnil,omitempty" name:"RealTotalCost"`

	// 现金账户支出：通过现金账户支付的金额
	CashPayAmount *string `json:"CashPayAmount,omitnil,omitempty" name:"CashPayAmount"`

	// 赠送账户支出：使用赠送金支付的金额
	IncentivePayAmount *string `json:"IncentivePayAmount,omitnil,omitempty" name:"IncentivePayAmount"`

	// 优惠券支出：使用各类优惠券（如代金券、现金券等）支付的金额
	VoucherPayAmount *string `json:"VoucherPayAmount,omitnil,omitempty" name:"VoucherPayAmount"`

	// 分成金账户支出：通过分成金账户支付的金额
	TransferPayAmount *string `json:"TransferPayAmount,omitnil,omitempty" name:"TransferPayAmount"`

	// 原价，单位为元。TotalCost字段自账单3.0（即2021-05）之后开始生效，账单3.0之前返回"-"。合同价的情况下，TotalCost字段与官网价格存在差异，也返回“-”。
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`
}

type TagsForm struct {
	// <p>分账标签键</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>分账标签值列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TagValue []*string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type UinTempAmountModel struct {
	// <p>用户uin</p>
	Uin *string `json:"Uin,omitnil,omitempty" name:"Uin"`

	// <p>临时额度</p><p>单位：分</p>
	TempAmount *float64 `json:"TempAmount,omitnil,omitempty" name:"TempAmount"`

	// <p>开始时间</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type UsageDetails struct {
	// 商品名
	ProductName *string `json:"ProductName,omitnil,omitempty" name:"ProductName"`

	// 商品细节
	SubProductName *string `json:"SubProductName,omitnil,omitempty" name:"SubProductName"`

	// 产品码	
	ProductCode *string `json:"ProductCode,omitnil,omitempty" name:"ProductCode"`

	// 子产品码	
	SubProductCode *string `json:"SubProductCode,omitnil,omitempty" name:"SubProductCode"`

	// 计费项码	
	BillingItemCode *string `json:"BillingItemCode,omitnil,omitempty" name:"BillingItemCode"`

	// 计费细项码	
	SubBillingItemCode *string `json:"SubBillingItemCode,omitnil,omitempty" name:"SubBillingItemCode"`

	// 产品英文名	
	ProductEnName *string `json:"ProductEnName,omitnil,omitempty" name:"ProductEnName"`

	// 子产品英文名	
	SubProductEnName *string `json:"SubProductEnName,omitnil,omitempty" name:"SubProductEnName"`

	// 结算周期	
	CalcUnit *string `json:"CalcUnit,omitnil,omitempty" name:"CalcUnit"`

	// payMode为prepay 且 payScene为common的情况下存在
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`
}

type UsageRecords struct {
	// 使用金额（微分）
	UsedAmount *int64 `json:"UsedAmount,omitnil,omitempty" name:"UsedAmount"`

	// 使用时间
	UsedTime *string `json:"UsedTime,omitnil,omitempty" name:"UsedTime"`

	// 使用记录细节
	UsageDetails []*UsageDetails `json:"UsageDetails,omitnil,omitempty" name:"UsageDetails"`

	// 付费模式
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 查询的券id
	VoucherId *string `json:"VoucherId,omitnil,omitempty" name:"VoucherId"`

	// 交易场景：（adjust：调账、common：正常交易场景）
	PayScene *string `json:"PayScene,omitnil,omitempty" name:"PayScene"`

	// 唯一id,对应交易:预付费的dealName,调账/后付费的outTradeNo
	SeqId *string `json:"SeqId,omitnil,omitempty" name:"SeqId"`
}

type VoucherInfos struct {
	// 代金券拥有者
	OwnerUin *string `json:"OwnerUin,omitnil,omitempty" name:"OwnerUin"`

	// 券状态：待使用：unUsed，已使用： used，已发货：delivered，已作废： cancel，已过期：overdue
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 代金券面额（微分）
	NominalValue *int64 `json:"NominalValue,omitnil,omitempty" name:"NominalValue"`

	// 剩余金额（微分）
	Balance *int64 `json:"Balance,omitnil,omitempty" name:"Balance"`

	// 代金券id
	VoucherId *string `json:"VoucherId,omitnil,omitempty" name:"VoucherId"`

	// postPay后付费/prePay预付费/riPay预留实例/空字符串或者'*'表示全部模式
	PayMode *string `json:"PayMode,omitnil,omitempty" name:"PayMode"`

	// 付费场景PayMode=postPay时：spotpay-竞价实例,"settle account"-普通后付费PayMode=prePay时：purchase-包年包月新购，renew-包年包月续费（自动续费），modify-包年包月配置变更(变配）PayMode=riPay时：oneOffFee-预留实例预付，hourlyFee-预留实例每小时扣费，*-支持全部付费场景
	PayScene *string `json:"PayScene,omitnil,omitempty" name:"PayScene"`

	// 有效期生效时间
	BeginTime *string `json:"BeginTime,omitnil,omitempty" name:"BeginTime"`

	// 有效期截止时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 适用商品信息
	ApplicableProducts *ApplicableProducts `json:"ApplicableProducts,omitnil,omitempty" name:"ApplicableProducts"`

	// 不适用商品信息
	ExcludedProducts []*ExcludedProducts `json:"ExcludedProducts,omitnil,omitempty" name:"ExcludedProducts"`

	// 使用说明/批次备注
	PolicyRemark *string `json:"PolicyRemark,omitnil,omitempty" name:"PolicyRemark"`

	// 发券时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`
}

type WaveThresholdForm struct {
	// ACTUAL 实际金额，FORECAST 预测金额
	// 注意：此字段可能返回 null，表示取不到有效值。
	WarnType *string `json:"WarnType,omitnil,omitempty" name:"WarnType"`

	// 波动阈值（大于等于0）
	// 注意：此字段可能返回 null，表示取不到有效值。
	Threshold *string `json:"Threshold,omitnil,omitempty" name:"Threshold"`

	// 告警类型：chain 环比，yoy 同比，fix 固定值
	// （支持类型：日环比 chain day，日同比周维度 chain weekday，日同比月维度 yoy  day，日固定值 fix day，月环比 chain month，月固定值 fix month）
	// 注意：此字段可能返回 null，表示取不到有效值。
	MetaType *string `json:"MetaType,omitnil,omitempty" name:"MetaType"`

	// 告警维度：day 日，month 月，weekday 周
	// （支持类型：日环比 chain day，日同比周维度 chain weekday，日同比月维度 yoy  day，日固定值 fix day，月环比 chain month，月固定值 fix month）
	// 注意：此字段可能返回 null，表示取不到有效值。
	PeriodType *string `json:"PeriodType,omitnil,omitempty" name:"PeriodType"`
}