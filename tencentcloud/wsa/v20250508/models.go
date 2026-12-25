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

package v20250508

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

// Predefined struct for user
type SearchProRequestParams struct {
	// <p>搜索词</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>返回结果类型，不传默认为0。（<strong>仅旗舰版支持该参数</strong>）</p><p>枚举值：</p><ul><li>0： 公开网页信源结果<pre><code>  注：旗舰版在此模式下会额外返回一部分不影响接口耗时的“优质权威垂直信源”结果。</code></pre></li><li>1： 优质权威垂直信源结果</li><li>2： 混合结果</li></ul>
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>指定网址搜索/过滤。</p><ul><li>指定网址搜索：需要查询某个特定网址的内容时，传入&quot;Site=qq.com|sohu.com&quot;，实现只搜索qq.com和sohu.com的结果；每次搜索仅支持指定20个域名。</li><li>指定网址过滤：需要排除某个特定网址的内容时，传入&quot;Site=exclude:qq.com|sohu.com&quot;，实现过滤qq.com和sohu.com的结果；每次搜索最多支持过滤20个域名。</li></ul><p>注意： 该参数与mode参数共同使用时，仅对公开网页信源结果（自然结果）生效，对优质权威垂直信源结果（VR卡）不生效。</p>
	Site *string `json:"Site,omitnil,omitempty" name:"Site"`

	// <p>控制返回结果条数，可取值：cnt=10/20/30/40/50。</p><p>枚举值：</p><ul><li>10： 返回10条结果</li><li>20： 返回20条结果</li><li>30： 返回30条结果</li><li>40： 返回40条结果</li><li>50： 返回50条结果</li></ul>
	Cnt *int64 `json:"Cnt,omitnil,omitempty" name:"Cnt"`

	// <p>垂直领域搜索。（<strong>仅旗舰版支持该参数</strong>）</p><p>枚举值：</p><ul><li>gov： 政府</li><li>news： 新闻</li><li>acad： 学术</li><li>finance： 财经</li></ul>
	Industry *string `json:"Industry,omitnil,omitempty" name:"Industry"`

	// <p>大模型友好摘要开关字段</p><p>枚举值：</p><ul><li>open_summary： 【<strong>默认开启</strong>】passage 摘要升级为模型友好摘要，模型根据 query 相关性，从原文中抽取最相关的片段组成摘要，内容均来自原文，更简洁、更相关、更省 token。</li><li>close_summary： passage 摘要关闭模型提炼抽取，回退为原始摘要，可节省约 30ms 耗时。</li></ul>
	Switch *string `json:"Switch,omitnil,omitempty" name:"Switch"`

	// <p>搜索时效范围，以下五种入参形态不支持混合使用。</p><ul><li><p>d[N]：最近N天，N取值1-30整数，N值为空时默认N=1。</p></li><li><p>m[N]：最近N月，N取值1-12整数，N值为空时默认N=1。</p></li><li><p>y[N]：最近N年，N取值1-5整数，N值为空时默认N=1。</p></li><li><p>yyyy-mm-dd：指定某一日。（不得早于1970-01-01，不得晚于请求当天日期）</p></li><li><p>yyyy-mm-dd,yyyy-mm-dd：从日期A至日期B，包含AB。（日期B不得晚于日期A；二者均不得早于1970-01-01，不得晚于请求当天日期）</p></li></ul><p>示例：2026.6.15分别传参d2/m2/y2进行搜索，则搜索结果的时间范围分别为“2026.6.15、2026.6.14”/“2026.6、2026.5”/“2026、2025”，以此类推。</p><p>枚举值：</p><ul><li>d7： 最近七天</li><li>m3： 最近三月</li><li>y2： 最近两年</li><li>2026-08-20： 2026-08-20当天</li><li>2026-08-20,2026-08-30： 2026-08-20至2026-08-30</li></ul>
	Freshness *string `json:"Freshness,omitnil,omitempty" name:"Freshness"`

	// <p>返回附件子链信息（<strong>仅旗舰版支持该参数</strong>）</p><p>附件子链信息包括&quot;子链标题&quot;和&quot;子链URL&quot;，单个doc最多返回10条子链信息。</p><ul><li>true：返回</li><li>false：不返回</li><li>未传参时默认不返回</li></ul>
	Deeplinks *bool `json:"Deeplinks,omitnil,omitempty" name:"Deeplinks"`

	// <p>是否返回content全文，未传参默认返回截断content</p><p>枚举值：</p><ul><li>true： 返回content全文</li><li>false： 不返回content</li></ul>
	NeedContent *bool `json:"NeedContent,omitnil,omitempty" name:"NeedContent"`

	// <p>请求版本</p><p>枚举值：</p><ul><li>general： 通用版</li><li>flagship： 旗舰版</li></ul><p>默认值：不传时使用账号在控制台设置的默认版本</p>
	VersionID *string `json:"VersionID,omitnil,omitempty" name:"VersionID"`

	// <p>信源范围控制</p><p>枚举值：</p><ul><li>global_acc： 召回境内+境外低风险站点</li><li>cn_only： 只召回境内站点，过滤全部境外站点</li><li>icp_only： 只召回境内有ICP备案站点</li></ul>
	SourceScope *string `json:"SourceScope,omitnil,omitempty" name:"SourceScope"`
}

type SearchProRequest struct {
	*tchttp.BaseRequest
	
	// <p>搜索词</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>返回结果类型，不传默认为0。（<strong>仅旗舰版支持该参数</strong>）</p><p>枚举值：</p><ul><li>0： 公开网页信源结果<pre><code>  注：旗舰版在此模式下会额外返回一部分不影响接口耗时的“优质权威垂直信源”结果。</code></pre></li><li>1： 优质权威垂直信源结果</li><li>2： 混合结果</li></ul>
	Mode *int64 `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>指定网址搜索/过滤。</p><ul><li>指定网址搜索：需要查询某个特定网址的内容时，传入&quot;Site=qq.com|sohu.com&quot;，实现只搜索qq.com和sohu.com的结果；每次搜索仅支持指定20个域名。</li><li>指定网址过滤：需要排除某个特定网址的内容时，传入&quot;Site=exclude:qq.com|sohu.com&quot;，实现过滤qq.com和sohu.com的结果；每次搜索最多支持过滤20个域名。</li></ul><p>注意： 该参数与mode参数共同使用时，仅对公开网页信源结果（自然结果）生效，对优质权威垂直信源结果（VR卡）不生效。</p>
	Site *string `json:"Site,omitnil,omitempty" name:"Site"`

	// <p>控制返回结果条数，可取值：cnt=10/20/30/40/50。</p><p>枚举值：</p><ul><li>10： 返回10条结果</li><li>20： 返回20条结果</li><li>30： 返回30条结果</li><li>40： 返回40条结果</li><li>50： 返回50条结果</li></ul>
	Cnt *int64 `json:"Cnt,omitnil,omitempty" name:"Cnt"`

	// <p>垂直领域搜索。（<strong>仅旗舰版支持该参数</strong>）</p><p>枚举值：</p><ul><li>gov： 政府</li><li>news： 新闻</li><li>acad： 学术</li><li>finance： 财经</li></ul>
	Industry *string `json:"Industry,omitnil,omitempty" name:"Industry"`

	// <p>大模型友好摘要开关字段</p><p>枚举值：</p><ul><li>open_summary： 【<strong>默认开启</strong>】passage 摘要升级为模型友好摘要，模型根据 query 相关性，从原文中抽取最相关的片段组成摘要，内容均来自原文，更简洁、更相关、更省 token。</li><li>close_summary： passage 摘要关闭模型提炼抽取，回退为原始摘要，可节省约 30ms 耗时。</li></ul>
	Switch *string `json:"Switch,omitnil,omitempty" name:"Switch"`

	// <p>搜索时效范围，以下五种入参形态不支持混合使用。</p><ul><li><p>d[N]：最近N天，N取值1-30整数，N值为空时默认N=1。</p></li><li><p>m[N]：最近N月，N取值1-12整数，N值为空时默认N=1。</p></li><li><p>y[N]：最近N年，N取值1-5整数，N值为空时默认N=1。</p></li><li><p>yyyy-mm-dd：指定某一日。（不得早于1970-01-01，不得晚于请求当天日期）</p></li><li><p>yyyy-mm-dd,yyyy-mm-dd：从日期A至日期B，包含AB。（日期B不得晚于日期A；二者均不得早于1970-01-01，不得晚于请求当天日期）</p></li></ul><p>示例：2026.6.15分别传参d2/m2/y2进行搜索，则搜索结果的时间范围分别为“2026.6.15、2026.6.14”/“2026.6、2026.5”/“2026、2025”，以此类推。</p><p>枚举值：</p><ul><li>d7： 最近七天</li><li>m3： 最近三月</li><li>y2： 最近两年</li><li>2026-08-20： 2026-08-20当天</li><li>2026-08-20,2026-08-30： 2026-08-20至2026-08-30</li></ul>
	Freshness *string `json:"Freshness,omitnil,omitempty" name:"Freshness"`

	// <p>返回附件子链信息（<strong>仅旗舰版支持该参数</strong>）</p><p>附件子链信息包括&quot;子链标题&quot;和&quot;子链URL&quot;，单个doc最多返回10条子链信息。</p><ul><li>true：返回</li><li>false：不返回</li><li>未传参时默认不返回</li></ul>
	Deeplinks *bool `json:"Deeplinks,omitnil,omitempty" name:"Deeplinks"`

	// <p>是否返回content全文，未传参默认返回截断content</p><p>枚举值：</p><ul><li>true： 返回content全文</li><li>false： 不返回content</li></ul>
	NeedContent *bool `json:"NeedContent,omitnil,omitempty" name:"NeedContent"`

	// <p>请求版本</p><p>枚举值：</p><ul><li>general： 通用版</li><li>flagship： 旗舰版</li></ul><p>默认值：不传时使用账号在控制台设置的默认版本</p>
	VersionID *string `json:"VersionID,omitnil,omitempty" name:"VersionID"`

	// <p>信源范围控制</p><p>枚举值：</p><ul><li>global_acc： 召回境内+境外低风险站点</li><li>cn_only： 只召回境内站点，过滤全部境外站点</li><li>icp_only： 只召回境内有ICP备案站点</li></ul>
	SourceScope *string `json:"SourceScope,omitnil,omitempty" name:"SourceScope"`
}

func (r *SearchProRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchProRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Query")
	delete(f, "Mode")
	delete(f, "Site")
	delete(f, "Cnt")
	delete(f, "Industry")
	delete(f, "Switch")
	delete(f, "Freshness")
	delete(f, "Deeplinks")
	delete(f, "NeedContent")
	delete(f, "VersionID")
	delete(f, "SourceScope")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "SearchProRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type SearchProResponseParams struct {
	// <p>原始查询语</p>
	Query *string `json:"Query,omitnil,omitempty" name:"Query"`

	// <p>搜索结果页面详情，格式为json字符串。</p><ul><li><p>title：结果标题</p></li><li><p>date：内容发布时间</p></li><li><p>url：内容发布源url</p></li><li><p>passage：摘要</p></li><li><p>content：默认返回截断正文，通过入参NeedContent控制返回完整正文或关闭正文</p></li><li><p>site：网站名称，部分不知名站点结果可能为空</p></li><li><p>score：相关性得分，取值0～1，越靠近1表示越相关</p></li><li><p>authority_level：权威度得分，取值0～5，数值越大表示越权威</p></li><li><p>pics：图片列表，单个doc返回0～10条</p><ul><li>caption：图片描述</li><li>origin_url：源图url地址</li></ul></li><li><p>favicon：网站图标链接，部分不知名站点结果可能为空</p></li><li><p>deeplinks：附件子链信息，单个doc最多返回10条子链信息。（<strong>仅旗舰版返回该字段，通过Deeplinks入参控制</strong>）</p><ul><li>title：子链标题</li><li>url：子链地址</li></ul></li></ul>
	Pages []*string `json:"Pages,omitnil,omitempty" name:"Pages"`

	// <p>用户版本：general/flagship（通用/旗舰）</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>提示信息</p>
	Msg *string `json:"Msg,omitnil,omitempty" name:"Msg"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type SearchProResponse struct {
	*tchttp.BaseResponse
	Response *SearchProResponseParams `json:"Response"`
}

func (r *SearchProResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *SearchProResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}