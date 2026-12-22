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

package v20201229

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AIGCRecognitionResult struct {
	// <p>一级标签名</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// <p>一级标签码</p>
	LabelCode *string `json:"LabelCode,omitnil,omitempty" name:"LabelCode"`

	// <p>分数</p>
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// <p>该vad片段在原始音频片段中的起始时间偏移</p>
	StartTime *float64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>该vad片段在原始音频片段中的结束时间偏移</p>
	EndTime *float64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>建议值</p>
	Suggestion *string `json:"Suggestion,omitnil,omitempty" name:"Suggestion"`

	// <p>二级标签名</p>
	SubLabel *string `json:"SubLabel,omitnil,omitempty" name:"SubLabel"`

	// <p>二级标签码</p>
	SubLabelCode *string `json:"SubLabelCode,omitnil,omitempty" name:"SubLabelCode"`

	// <p>三级标签名</p>
	SubTag *string `json:"SubTag,omitnil,omitempty" name:"SubTag"`

	// <p>三级标签码</p>
	SubTagCode *string `json:"SubTagCode,omitnil,omitempty" name:"SubTagCode"`
}

type AudioResult struct {
	// <p>该字段用于返回审核内容是否命中审核模型；取值：0（<strong>未命中</strong>）、1（<strong>命中</strong>）。</p>
	HitFlag *int64 `json:"HitFlag,omitnil,omitempty" name:"HitFlag"`

	// <p>该字段用于返回检测结果所对应的恶意标签。<br>返回值：<strong>Normal</strong>：正常，<strong>Porn</strong>：色情，<strong>Abuse</strong>：谩骂，<strong>Ad</strong>：广告，<strong>Custom</strong>：自定义违规；以及其他令人反感、不安全或不适宜的内容类型。</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// <p>该字段用于返回后续操作建议。当您获取到判定结果后，返回值表示具体的后续建议操作。<br><br>返回值：<strong>Block</strong>：建议屏蔽，<strong>Review</strong> ：建议人工复审，<strong>Pass</strong>：建议通过</p>
	Suggestion *string `json:"Suggestion,omitnil,omitempty" name:"Suggestion"`

	// <p>该字段用于返回当前标签下的置信度，取值范围：0（<strong>置信度最低</strong>）-100（<strong>置信度最高</strong> ），越高代表文本越有可能属于当前返回的标签；如：<em>色情 99</em>，则表明该文本非常有可能属于色情内容。</p>
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// <p>该字段用于返回音频文件经ASR识别后的文本信息。最长可识别<strong>5小时</strong>的音频文件，若超出时长限制，接口将会报错。</p>
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`

	// <p>该字段用于返回审核结果的访问链接（URL）。<br>备注：链接默认有效期为12小时。如果您需要更长时效的链接，请使用<a href="https://cloud.tencent.com/document/product/1265/104001">COS预签名</a>功能更新签名时效。</p>
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// <p>该字段用于返回音频文件的时长，单位为毫秒。</p>
	Duration *string `json:"Duration,omitnil,omitempty" name:"Duration"`

	// <p>该字段用于返回额外附加信息，不同客户或Biztype下返回信息不同。</p>
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`

	// <p>该字段用于返回音频文件经ASR识别后产生的文本的详细审核结果。具体结果内容请参见AudioResultDetailLanguageResult数据结构的细节描述。</p>
	TextResults []*AudioResultDetailTextResult `json:"TextResults,omitnil,omitempty" name:"TextResults"`

	// <p>该字段用于返回音频文件呻吟检测的详细审核结果。具体结果内容请参见AudioResultDetailMoanResult数据结构的细节描述。</p>
	MoanResults []*AudioResultDetailMoanResult `json:"MoanResults,omitnil,omitempty" name:"MoanResults"`

	// <p>该字段用于返回音频小语种检测的详细审核结果。具体结果内容请参见AudioResultDetailLanguageResult数据结构的细节描述。</p>
	LanguageResults []*AudioResultDetailLanguageResult `json:"LanguageResults,omitnil,omitempty" name:"LanguageResults"`

	// <p>该字段用于返回当前标签（Lable）下的二级标签。</p>
	SubLabel *string `json:"SubLabel,omitnil,omitempty" name:"SubLabel"`

	// <p>识别类标签结果信息列表</p>
	RecognitionResults []*RecognitionResult `json:"RecognitionResults,omitnil,omitempty" name:"RecognitionResults"`

	// <p>说话人结果</p>
	SpeakerResults []*SpeakerResults `json:"SpeakerResults,omitnil,omitempty" name:"SpeakerResults"`

	// <p>歌曲识别结果</p>
	LabelResults []*LabelResults `json:"LabelResults,omitnil,omitempty" name:"LabelResults"`

	// <p>出行结果</p>
	TravelResults []*TravelResults `json:"TravelResults,omitnil,omitempty" name:"TravelResults"`

	// <p>三级标签</p>
	SubTag *string `json:"SubTag,omitnil,omitempty" name:"SubTag"`

	// <p>三级标签码</p>
	SubTagCode *string `json:"SubTagCode,omitnil,omitempty" name:"SubTagCode"`

	// <p>审核检测类型</p>
	HitType *string `json:"HitType,omitnil,omitempty" name:"HitType"`

	// <p>ASR句子的起止时间</p>
	Sentences []*Sentence `json:"Sentences,omitnil,omitempty" name:"Sentences"`

	// <p>切片请求ID</p>
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`

	// <p>AIGC音频片段审核结果</p>
	AIGCRecognitionResults []*AIGCRecognitionResult `json:"AIGCRecognitionResults,omitnil,omitempty" name:"AIGCRecognitionResults"`

	// <p>命中信息</p>
	HitSnippetInfos []*HitSnippetInfos `json:"HitSnippetInfos,omitnil,omitempty" name:"HitSnippetInfos"`
}

type AudioResultDetailLanguageResult struct {
	// 该字段用于返回对应的语言种类信息。
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 该参数用于返回当前标签下的置信度，取值范围：0（**置信度最低**）-100（**置信度最高**），越高代表音频越有可能属于当前返回的语种标签；
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 该参数用于返回对应语种标签的片段在音频文件内的开始时间，单位为秒。
	StartTime *float64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 该参数用于返回对应语种标签的片段在音频文件内的结束时间，单位为秒。
	EndTime *float64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// *内测中，敬请期待*
	SubLabelCode *string `json:"SubLabelCode,omitnil,omitempty" name:"SubLabelCode"`
}

type AudioResultDetailMoanResult struct {
	// 该字段用于返回检测结果需要检测的内容类型，此处固定为**Moan**（呻吟）以调用呻吟检测功能。
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 该字段用于返回呻吟检测的置信度，取值范围：0（**置信度最低**）-100（**置信度最高**），越高代表音频越有可能属于呻吟内容。
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 该字段用于返回对应呻吟标签的片段在音频文件内的开始时间，单位为秒。
	StartTime *float64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 该字段用于返回对应呻吟标签的片段在音频文件内的结束时间，单位为秒。
	EndTime *float64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// *内测中，敬请期待*
	//
	// Deprecated: SubLabelCode is deprecated.
	SubLabelCode *string `json:"SubLabelCode,omitnil,omitempty" name:"SubLabelCode"`

	// 该字段用于返回当前标签（Lable）下的二级标签。
	SubLabel *string `json:"SubLabel,omitnil,omitempty" name:"SubLabel"`

	// 该字段用于返回基于恶意标签的后续操作建议。当您获取到判定结果后，返回值表示系统推荐的后续操作；建议您按照业务所需，对不同违规类型与建议值进行处理。<br>返回值：**Block**：建议屏蔽，**Review** ：建议人工复审，**Pass**：建议通过
	Suggestion *string `json:"Suggestion,omitnil,omitempty" name:"Suggestion"`
}

type AudioResultDetailSpeakerResult struct {
	// 该字段用于返回检测结果需要检测的内容类型。
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 该字段用于返回呻吟检测的置信度，取值范围：0（置信度最低）-100（置信度最高），越高代表音频越有可能属于说话人声纹。
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 该字段用于返回对应说话人的片段在音频文件内的开始时间，单位为秒。
	StartTime *float64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 该字段用于返回对应说话人的片段在音频文件内的结束时间，单位为秒。
	EndTime *float64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type AudioResultDetailTextResult struct {
	// 该字段用于返回检测结果所对应的恶意标签。<br>返回值：**Normal**：正常，**Porn**：色情，**Abuse**：谩骂，**Ad**：广告，**Custom**：自定义违规；以及其他令人反感、不安全或不适宜的内容类型。
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 该字段用于返回ASR识别出的文本内容命中的关键词信息，用于标注内容违规的具体原因（如：加我微信）。该参数可能会有多个返回值，代表命中的多个关键词；若返回值为空，Score不为空，则代表识别结果所对应的恶意标签（Label）来自于语义模型判断的返回值。
	Keywords []*string `json:"Keywords,omitnil,omitempty" name:"Keywords"`

	// 该字段**仅当Label为Custom：自定义关键词时该参数有效**,用于返回自定义库的ID，以方便自定义库管理和配置。
	LibId *string `json:"LibId,omitnil,omitempty" name:"LibId"`

	// 该字段**仅当Label为Custom：自定义关键词时该参数有效**,用于返回自定义库的名称,以方便自定义库管理和配置。
	LibName *string `json:"LibName,omitnil,omitempty" name:"LibName"`

	// 该字段用于返回当前标签下的置信度，取值范围：0（**置信度最低**）-100（**置信度最高**），越高代表文本越有可能属于当前返回的标签；如：*色情 99*，则表明该文本非常有可能属于色情内容。
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 该字段用于返回后续操作建议。当您获取到判定结果后，返回值表示具体的后续建议操作。<br>
	// 返回值：**Block**：建议屏蔽，**Review** ：建议人工复审，**Pass**：建议通过
	Suggestion *string `json:"Suggestion,omitnil,omitempty" name:"Suggestion"`

	// 该字段用于返回自定义关键词对应的词库类型，取值为**1**（黑白库）和**2**（自定义关键词库），若未配置自定义关键词库,则默认值为1（黑白库匹配）。
	LibType *int64 `json:"LibType,omitnil,omitempty" name:"LibType"`

	// 该字段用于返回当前标签（Lable）下的二级标签。
	SubLabel *string `json:"SubLabel,omitnil,omitempty" name:"SubLabel"`

	// 该字段用于命中的关键词信息
	HitInfos []*HitInfo `json:"HitInfos,omitnil,omitempty" name:"HitInfos"`
}

type AudioSegments struct {
	// 该字段用于返回音频片段的开始时间，单位为秒。对于点播文件，该参数代表对应音频相对于完整音轨的偏移时间，如0（代表不偏移），5（音轨开始后5秒），10（音轨开始后10秒）；对于直播文件，该参数则返回对应音频片段开始时的Unix时间戳，如：1594650717。
	OffsetTime *string `json:"OffsetTime,omitnil,omitempty" name:"OffsetTime"`

	// 该字段用于返回音频片段的具体审核结果，详细内容敬请参考AudioResult数据结构的描述。
	Result *AudioResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 入库时间
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`
}

type BucketInfo struct {
	// 该字段用于标识腾讯云对象存储的存储桶名称,关于文件桶的详细信息敬请参考 [腾讯云存储相关说明](https://cloud.tencent.com/document/product/436/44352)。
	Bucket *string `json:"Bucket,omitnil,omitempty" name:"Bucket"`

	// 该字段用于标识腾讯云对象存储的托管机房的分布地区，对象存储 COS 的数据存放在这些地域的存储桶中。
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 该字段用于标识腾讯云对象存储的对象Key,对象作为基本单元被存放在存储桶中；用户可以通过腾讯云控制台、API、SDK 等多种方式管理对象。有关对象的详细描述敬请参阅相应 [产品文档](https://cloud.tencent.com/document/product/436/13324)。
	Object *string `json:"Object,omitnil,omitempty" name:"Object"`
}

// Predefined struct for user
type CancelTaskRequestParams struct {
	// 该字段表示创建音频审核任务后返回的任务ID（在Results参数中），用于标识需要取消的审核任务。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

type CancelTaskRequest struct {
	*tchttp.BaseRequest
	
	// 该字段表示创建音频审核任务后返回的任务ID（在Results参数中），用于标识需要取消的审核任务。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

func (r *CancelTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CancelTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CancelTaskResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CancelTaskResponse struct {
	*tchttp.BaseResponse
	Response *CancelTaskResponseParams `json:"Response"`
}

func (r *CancelTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CancelTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAudioModerationSyncTaskRequestParams struct {
	// <p>Biztype为策略的具体的编号，用于接口调度，在内容安全控制台中可配置。不同Biztype关联不同的业务场景与识别能力策略，调用前请确认正确的Biztype。Biztype仅为数字、字母与下划线的组合，长度为3-32个字符；调用时不传入Biztype代表采用默认的识别策略。</p>
	BizType *string `json:"BizType,omitnil,omitempty" name:"BizType"`

	// <p>数据标识，可以由英文字母、数字、下划线、-、@#组成，不超过64个字符</p>
	DataId *string `json:"DataId,omitnil,omitempty" name:"DataId"`

	// <p>音频文件资源格式，当前支持格式：wav、mp3、m4a，请按照实际文件格式填入。</p>
	FileFormat *string `json:"FileFormat,omitnil,omitempty" name:"FileFormat"`

	// <p>文件名称，可以由英文字母、数字、下划线、-、@#组成，不超过64个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>数据Base64编码，短音频同步接口仅支持传入音频内容；<br>支持范围：文件大小不能超过5M，时长不可超过60s；<br>支持格式：wav (PCM编码)、mp3、m4a (采样率：16kHz~48kHz，位深：16bit 小端，声道数：单声道/双声道，建议格式：16kHz/16bit/单声道)。</p>
	FileContent *string `json:"FileContent,omitnil,omitempty" name:"FileContent"`

	// <p>音频资源访问链接，与FileContent参数必须二选一输入；<br>支持范围及格式：同FileContent；</p>
	FileUrl *string `json:"FileUrl,omitnil,omitempty" name:"FileUrl"`

	// <p>业务自定的业务Tag</p>
	BizTag *string `json:"BizTag,omitnil,omitempty" name:"BizTag"`
}

type CreateAudioModerationSyncTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>Biztype为策略的具体的编号，用于接口调度，在内容安全控制台中可配置。不同Biztype关联不同的业务场景与识别能力策略，调用前请确认正确的Biztype。Biztype仅为数字、字母与下划线的组合，长度为3-32个字符；调用时不传入Biztype代表采用默认的识别策略。</p>
	BizType *string `json:"BizType,omitnil,omitempty" name:"BizType"`

	// <p>数据标识，可以由英文字母、数字、下划线、-、@#组成，不超过64个字符</p>
	DataId *string `json:"DataId,omitnil,omitempty" name:"DataId"`

	// <p>音频文件资源格式，当前支持格式：wav、mp3、m4a，请按照实际文件格式填入。</p>
	FileFormat *string `json:"FileFormat,omitnil,omitempty" name:"FileFormat"`

	// <p>文件名称，可以由英文字母、数字、下划线、-、@#组成，不超过64个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>数据Base64编码，短音频同步接口仅支持传入音频内容；<br>支持范围：文件大小不能超过5M，时长不可超过60s；<br>支持格式：wav (PCM编码)、mp3、m4a (采样率：16kHz~48kHz，位深：16bit 小端，声道数：单声道/双声道，建议格式：16kHz/16bit/单声道)。</p>
	FileContent *string `json:"FileContent,omitnil,omitempty" name:"FileContent"`

	// <p>音频资源访问链接，与FileContent参数必须二选一输入；<br>支持范围及格式：同FileContent；</p>
	FileUrl *string `json:"FileUrl,omitnil,omitempty" name:"FileUrl"`

	// <p>业务自定的业务Tag</p>
	BizTag *string `json:"BizTag,omitnil,omitempty" name:"BizTag"`
}

func (r *CreateAudioModerationSyncTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAudioModerationSyncTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BizType")
	delete(f, "DataId")
	delete(f, "FileFormat")
	delete(f, "Name")
	delete(f, "FileContent")
	delete(f, "FileUrl")
	delete(f, "BizTag")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAudioModerationSyncTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAudioModerationSyncTaskResponseParams struct {
	// <p>请求接口时传入的数据标识</p>
	DataId *string `json:"DataId,omitnil,omitempty" name:"DataId"`

	// <p>文件名称，可以由英文字母、数字、下划线、-、@#组成，不超过64个字符</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Biztype为策略的具体的编号，用于接口调度，在内容安全控制台中可配置。不同Biztype关联不同的业务场景与识别能力策略，调用前请确认正确的Biztype。Biztype仅为数字、字母与下划线的组合，长度为3-32个字符；调用时不传入Biztype代表采用默认的识别策略。</p>
	BizType *string `json:"BizType,omitnil,omitempty" name:"BizType"`

	// <p>智能审核服务对于内容违规类型的等级，可选值：<br>Pass 建议通过；<br>Review 建议复审；<br>Block 建议屏蔽；</p>
	Suggestion *string `json:"Suggestion,omitnil,omitempty" name:"Suggestion"`

	// <p>智能审核服务对于内容违规类型的判断，详见返回值列表<br>如：Label：Porn（色情）；</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// <p>音频文本，备注：这里的文本最大只返回前1000个字符</p>
	AsrText *string `json:"AsrText,omitnil,omitempty" name:"AsrText"`

	// <p>音频中对话内容审核结果；</p>
	TextResults []*TextResult `json:"TextResults,omitnil,omitempty" name:"TextResults"`

	// <p>音频中低俗内容审核结果；</p>
	MoanResults []*MoanResult `json:"MoanResults,omitnil,omitempty" name:"MoanResults"`

	// <p>该字段用于返回当前标签（Lable）下的二级标签。</p>
	SubLabel *string `json:"SubLabel,omitnil,omitempty" name:"SubLabel"`

	// <p>该字段用于返回音频小语种检测的详细审核结果。具体结果内容请参见AudioResultDetailLanguageResult数据结构的细节描述。</p>
	LanguageResults []*AudioResultDetailLanguageResult `json:"LanguageResults,omitnil,omitempty" name:"LanguageResults"`

	// <p>音频中说话人识别返回结果；</p>
	SpeakerResults []*AudioResultDetailSpeakerResult `json:"SpeakerResults,omitnil,omitempty" name:"SpeakerResults"`

	// <p>识别类标签结果信息列表</p>
	RecognitionResults []*RecognitionResult `json:"RecognitionResults,omitnil,omitempty" name:"RecognitionResults"`

	// <p>识别音频时长，单位为毫秒；</p>
	Duration *string `json:"Duration,omitnil,omitempty" name:"Duration"`

	// <p>是否命中(0:否, 1: 是)</p>
	HitFlag *int64 `json:"HitFlag,omitnil,omitempty" name:"HitFlag"`

	// <p>得分</p>
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// <p>三级标签</p>
	SubTag *string `json:"SubTag,omitnil,omitempty" name:"SubTag"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAudioModerationSyncTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateAudioModerationSyncTaskResponseParams `json:"Response"`
}

func (r *CreateAudioModerationSyncTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAudioModerationSyncTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAudioModerationTaskRequestParams struct {
	// <p>该字段表示输入的音频审核任务信息，具体输入内容请参见TaskInput数据结构的详细描述。<br> 备注：最多同时可创建<strong>10个任务</strong>。</p>
	Tasks []*TaskInput `json:"Tasks,omitnil,omitempty" name:"Tasks"`

	// <p>该字段表示使用的策略的具体编号，该字段需要先在<a href="https://console.cloud.tencent.com/cms/clouds/manage">内容安全控制台</a>中配置。<br>备注：不同Biztype关联不同的业务场景与识别能力策略，调用前请确认正确的Biztype。</p>
	BizType *string `json:"BizType,omitnil,omitempty" name:"BizType"`

	// <p>该字段表示输入的音频审核类型，取值含：<strong>AUDIO</strong>（点播音频）、<strong>LIVE_AUDIO</strong>（直播音频）、<strong>AUDIO_AIGC</strong>（AI生成识别）三种，默认值为AUDIO。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>可选参数，该字段表示回调签名的key信息，用于保证数据的安全性。 签名方法为在返回的HTTP头部添加 X-Signature 的字段，值为： seed + body 的 SHA256 编码和Hex字符串，在收到回调数据后，可以根据返回的body，用 <strong>sha256(seed + body)</strong>, 计算出 <code>X-Signature</code> 进行验证。<br>具体使用实例可参考 <a href="https://cloud.tencent.com/document/product/1219/104000#42dd87d2-580f-46cf-a953-639a787d1eda">回调签名示例</a>。</p>
	Seed *string `json:"Seed,omitnil,omitempty" name:"Seed"`

	// <p>接收审核信息回调地址。如果设置了该字段，在审核过程中发现违规音频片段结果将发送至该接口。更多详情请参阅<a href="https://cloud.tencent.com/document/product/1219/104000">回调配置说明</a>。</p>
	CallbackUrl *string `json:"CallbackUrl,omitnil,omitempty" name:"CallbackUrl"`

	// <p>该字段表示待检测对象对应的用户相关信息，若填入则可甄别相应违规风险用户</p>
	User *User `json:"User,omitnil,omitempty" name:"User"`

	// <p>业务自定义Tag</p>
	BizTag *string `json:"BizTag,omitnil,omitempty" name:"BizTag"`
}

type CreateAudioModerationTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>该字段表示输入的音频审核任务信息，具体输入内容请参见TaskInput数据结构的详细描述。<br> 备注：最多同时可创建<strong>10个任务</strong>。</p>
	Tasks []*TaskInput `json:"Tasks,omitnil,omitempty" name:"Tasks"`

	// <p>该字段表示使用的策略的具体编号，该字段需要先在<a href="https://console.cloud.tencent.com/cms/clouds/manage">内容安全控制台</a>中配置。<br>备注：不同Biztype关联不同的业务场景与识别能力策略，调用前请确认正确的Biztype。</p>
	BizType *string `json:"BizType,omitnil,omitempty" name:"BizType"`

	// <p>该字段表示输入的音频审核类型，取值含：<strong>AUDIO</strong>（点播音频）、<strong>LIVE_AUDIO</strong>（直播音频）、<strong>AUDIO_AIGC</strong>（AI生成识别）三种，默认值为AUDIO。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>可选参数，该字段表示回调签名的key信息，用于保证数据的安全性。 签名方法为在返回的HTTP头部添加 X-Signature 的字段，值为： seed + body 的 SHA256 编码和Hex字符串，在收到回调数据后，可以根据返回的body，用 <strong>sha256(seed + body)</strong>, 计算出 <code>X-Signature</code> 进行验证。<br>具体使用实例可参考 <a href="https://cloud.tencent.com/document/product/1219/104000#42dd87d2-580f-46cf-a953-639a787d1eda">回调签名示例</a>。</p>
	Seed *string `json:"Seed,omitnil,omitempty" name:"Seed"`

	// <p>接收审核信息回调地址。如果设置了该字段，在审核过程中发现违规音频片段结果将发送至该接口。更多详情请参阅<a href="https://cloud.tencent.com/document/product/1219/104000">回调配置说明</a>。</p>
	CallbackUrl *string `json:"CallbackUrl,omitnil,omitempty" name:"CallbackUrl"`

	// <p>该字段表示待检测对象对应的用户相关信息，若填入则可甄别相应违规风险用户</p>
	User *User `json:"User,omitnil,omitempty" name:"User"`

	// <p>业务自定义Tag</p>
	BizTag *string `json:"BizTag,omitnil,omitempty" name:"BizTag"`
}

func (r *CreateAudioModerationTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAudioModerationTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Tasks")
	delete(f, "BizType")
	delete(f, "Type")
	delete(f, "Seed")
	delete(f, "CallbackUrl")
	delete(f, "User")
	delete(f, "BizTag")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAudioModerationTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAudioModerationTaskResponseParams struct {
	// <p>该字段用于返回任务创建的结果，具体输出内容请参见TaskResult数据结构的详细描述。</p>
	Results []*TaskResult `json:"Results,omitnil,omitempty" name:"Results"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAudioModerationTaskResponse struct {
	*tchttp.BaseResponse
	Response *CreateAudioModerationTaskResponseParams `json:"Response"`
}

func (r *CreateAudioModerationTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAudioModerationTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTaskDetailRequestParams struct {
	// <p>该字段表示创建音频审核任务后返回的任务ID（在Results参数中），用于标识需要查询任务详情的审核任务。<br><br>备注：查询接口单次最大查询量为<strong>20条每次</strong>。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>该布尔字段表示是否展示全部的音频片段，取值：True(展示全部的音频分片)、False(只展示命中审核规则的音频分片)；默认值为False。</p>
	ShowAllSegments *bool `json:"ShowAllSegments,omitnil,omitempty" name:"ShowAllSegments"`
}

type DescribeTaskDetailRequest struct {
	*tchttp.BaseRequest
	
	// <p>该字段表示创建音频审核任务后返回的任务ID（在Results参数中），用于标识需要查询任务详情的审核任务。<br><br>备注：查询接口单次最大查询量为<strong>20条每次</strong>。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>该布尔字段表示是否展示全部的音频片段，取值：True(展示全部的音频分片)、False(只展示命中审核规则的音频分片)；默认值为False。</p>
	ShowAllSegments *bool `json:"ShowAllSegments,omitnil,omitempty" name:"ShowAllSegments"`
}

func (r *DescribeTaskDetailRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTaskDetailRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "TaskId")
	delete(f, "ShowAllSegments")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTaskDetailRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTaskDetailResponseParams struct {
	// <p>该字段用于返回创建音频审核任务后返回的任务ID（在Results参数中），用于标识需要查询任务详情的审核任务。</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>该字段用于返回调用音频审核接口时在Tasks参数内传入的数据ID参数，方便数据的辨别和管理。</p>
	DataId *string `json:"DataId,omitnil,omitempty" name:"DataId"`

	// <p>该字段用于返回调用音频审核接口时传入的BizType参数，方便数据的辨别和管理。</p>
	BizType *string `json:"BizType,omitnil,omitempty" name:"BizType"`

	// <p>该字段用于返回调用音频审核接口时传入的TaskInput参数中的任务名称，方便任务的识别与管理。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>该字段用于返回所查询内容的任务状态。<br><br>取值：<strong>FINISH</strong>（任务已完成）、<strong>PENDING</strong> （任务等待中）、<strong>RUNNING</strong> （任务进行中）、<strong>ERROR</strong> （任务出错）、<strong>CANCELLED</strong> （任务已取消）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>该字段用于返回调用音频审核接口时输入的音频审核类型，取值为：<strong>AUDIO</strong>（点播音频）和<strong>LIVE_AUDIO</strong>（直播音频），默认值为AUDIO。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>该字段用于返回基于恶意标签的后续操作建议。当您获取到判定结果后，返回值表示系统推荐的后续操作；建议您按照业务所需，对不同违规类型与建议值进行处理。<br>返回值：<strong>Block</strong>：建议屏蔽，<strong>Review</strong> ：建议人工复审，<strong>Pass</strong>：建议通过</p>
	Suggestion *string `json:"Suggestion,omitnil,omitempty" name:"Suggestion"`

	// <p>该字段用于返回检测结果所对应的恶意标签。<br>返回值：<strong>Porn</strong>：色情，<strong>Abuse</strong>：谩骂，<strong>Ad</strong>：广告，<strong>Custom</strong>：自定义违规；以及其他令人反感、不安全或不适宜的内容类型。</p>
	Labels []*TaskLabel `json:"Labels,omitnil,omitempty" name:"Labels"`

	// <p>该字段用于返回审核服务的媒体内容信息，主要包括传入文件类型和访问地址。</p>
	InputInfo *InputInfo `json:"InputInfo,omitnil,omitempty" name:"InputInfo"`

	// <p>该字段用于返回音频文件识别出的对应文本内容，最大支持<strong>前1000个字符</strong>。</p>
	AudioText *string `json:"AudioText,omitnil,omitempty" name:"AudioText"`

	// <p>该字段用于返回音频片段的审核结果，主要包括开始时间和音频审核的相应结果。<br>具体输出内容请参见AudioSegments及AudioResult数据结构的详细描述。</p>
	AudioSegments []*AudioSegments `json:"AudioSegments,omitnil,omitempty" name:"AudioSegments"`

	// <p>当任务状态为Error时，该字段用于返回对应错误的类型；任务状态非Error时，默认返回为空。</p>
	ErrorType *string `json:"ErrorType,omitnil,omitempty" name:"ErrorType"`

	// <p>当任务状态为Error时，该字段用于返回对应错误的详细描述，任务状态非Error时默认返回为空。</p>
	ErrorDescription *string `json:"ErrorDescription,omitnil,omitempty" name:"ErrorDescription"`

	// <p>该字段用于返回被查询任务创建的时间，格式采用 ISO 8601标准。</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>该字段用于返回被查询任务最后更新时间，格式采用 ISO 8601标准。</p>
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// <p>该字段用于返回检测结果所对应的标签。如果未命中恶意，返回Normal，如果命中恶意，则返回Labels中优先级最高的标签</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// <p>媒体信息</p>
	MediaInfo *MediaInfo `json:"MediaInfo,omitnil,omitempty" name:"MediaInfo"`

	// <p>命中信息</p>
	HitSnippetInfos []*HitSnippetInfos `json:"HitSnippetInfos,omitnil,omitempty" name:"HitSnippetInfos"`

	// <p>业务自定义Tag</p>
	BizTag *string `json:"BizTag,omitnil,omitempty" name:"BizTag"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTaskDetailResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTaskDetailResponseParams `json:"Response"`
}

func (r *DescribeTaskDetailResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTaskDetailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTasksRequestParams struct {
	// 该参数表示任务列表每页展示的任务条数，**默认值为10**（每页展示10条任务）。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 该参数表示任务筛选器的输入参数，可根据业务类型、审核文件类型、处理建议及任务状态筛选想要查看的审核任务，具体参数内容请参见TaskFilter数据结构的详细描述。
	Filter *TaskFilter `json:"Filter,omitnil,omitempty" name:"Filter"`

	// 该参数表示翻页时使用的Token信息，由系统自动生成，并在翻页时向下一个生成的页面传递此参数，以方便快速翻页功能的实现。当到最后一页时，该字段为空。
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// 该参数表示任务列表的开始时间，格式为ISO8601标准的时间戳。**默认值为最近3天**，若传入该参数，则在这一时间到EndTime之间的任务将会被筛选出来。<br>备注：该参数与Filter共同起到任务筛选作用，二者作用无先后顺序。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 该参数表示任务列表的结束时间，格式为ISO8601标准的时间戳。**默认值为空**，若传入该参数，则在这StartTime到这一时间之间的任务将会被筛选出来。<br>备注：该参数与Filter共同起到任务筛选作用，二者作用无先后顺序。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type DescribeTasksRequest struct {
	*tchttp.BaseRequest
	
	// 该参数表示任务列表每页展示的任务条数，**默认值为10**（每页展示10条任务）。
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 该参数表示任务筛选器的输入参数，可根据业务类型、审核文件类型、处理建议及任务状态筛选想要查看的审核任务，具体参数内容请参见TaskFilter数据结构的详细描述。
	Filter *TaskFilter `json:"Filter,omitnil,omitempty" name:"Filter"`

	// 该参数表示翻页时使用的Token信息，由系统自动生成，并在翻页时向下一个生成的页面传递此参数，以方便快速翻页功能的实现。当到最后一页时，该字段为空。
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// 该参数表示任务列表的开始时间，格式为ISO8601标准的时间戳。**默认值为最近3天**，若传入该参数，则在这一时间到EndTime之间的任务将会被筛选出来。<br>备注：该参数与Filter共同起到任务筛选作用，二者作用无先后顺序。
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 该参数表示任务列表的结束时间，格式为ISO8601标准的时间戳。**默认值为空**，若传入该参数，则在这StartTime到这一时间之间的任务将会被筛选出来。<br>备注：该参数与Filter共同起到任务筛选作用，二者作用无先后顺序。
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

func (r *DescribeTasksRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTasksRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Filter")
	delete(f, "PageToken")
	delete(f, "StartTime")
	delete(f, "EndTime")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeTasksRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeTasksResponseParams struct {
	// 该字段用于返回当前查询的任务总量，格式为int字符串。
	Total *string `json:"Total,omitnil,omitempty" name:"Total"`

	// 该字段用于返回当前页的任务详细数据，具体输出内容请参见TaskData数据结构的详细描述。
	Data []*TaskData `json:"Data,omitnil,omitempty" name:"Data"`

	// 该字段用于返回翻页时使用的Token信息，由系统自动生成，并在翻页时向下一个生成的页面传递此参数，以方便快速翻页功能的实现。当到最后一页时，该字段为空。
	PageToken *string `json:"PageToken,omitnil,omitempty" name:"PageToken"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeTasksResponse struct {
	*tchttp.BaseResponse
	Response *DescribeTasksResponseParams `json:"Response"`
}

func (r *DescribeTasksResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeTasksResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Duration struct {
	// <p>开始时间</p><p>单位：秒</p>
	Start *float64 `json:"Start,omitnil,omitempty" name:"Start"`

	// <p>结束时间</p><p>单位：秒</p>
	End *float64 `json:"End,omitnil,omitempty" name:"End"`
}

type HitInfo struct {
	// 标识模型命中还是关键词命中
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 命中关键词
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// 自定义词库名称
	LibName *string `json:"LibName,omitnil,omitempty" name:"LibName"`

	// 	位置信息
	Positions []*Position `json:"Positions,omitnil,omitempty" name:"Positions"`
}

type HitSnippetInfos struct {
	// <p>命中内容</p>
	Target *string `json:"Target,omitnil,omitempty" name:"Target"`

	// <p>文本命中的文本块</p>
	Snippet *string `json:"Snippet,omitnil,omitempty" name:"Snippet"`

	// <p>命中场景</p>
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`

	// <p>命中类型</p>
	AtomicCategory *string `json:"AtomicCategory,omitnil,omitempty" name:"AtomicCategory"`

	// <p>命中类型库/模型名称</p>
	AtomicName *string `json:"AtomicName,omitnil,omitempty" name:"AtomicName"`

	// <p>命中原子能力</p>
	AtomicId *string `json:"AtomicId,omitnil,omitempty" name:"AtomicId"`

	// <p>命中单位</p>
	UnitId *string `json:"UnitId,omitnil,omitempty" name:"UnitId"`

	// <p>命中单位名称</p>
	UnitName *string `json:"UnitName,omitnil,omitempty" name:"UnitName"`

	// <p>命中颗粒ID</p>
	ParticleId *string `json:"ParticleId,omitnil,omitempty" name:"ParticleId"`

	// <p>命中文本在原文起始位置</p>
	Positions []*Position `json:"Positions,omitnil,omitempty" name:"Positions"`

	// <p>命中音时间位置</p>
	Duration *Duration `json:"Duration,omitnil,omitempty" name:"Duration"`

	// <p>分数</p>
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`
}

type InputInfo struct {
	// <p>该字段表示文件访问类型，取值为<strong>URL</strong>（资源链接）和<strong>COS</strong> (腾讯云对象存储)。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>该字段表示文件访问的链接地址，格式为标准URL格式。<br> 备注：当Type为URL时此字段不为空。</p>
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// <p>该字段表示文件访问的腾讯云存储桶信息。<br> 备注：当Type为COS时此字段不为空。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BucketInfo *BucketInfo `json:"BucketInfo,omitnil,omitempty" name:"BucketInfo"`

	// <p>大模型审核可选输入图片列表</p>
	ImageUrlList []*string `json:"ImageUrlList,omitnil,omitempty" name:"ImageUrlList"`

	// <p>大模型审核场景下，base64编码的审核要求内容</p>
	TextContent *string `json:"TextContent,omitnil,omitempty" name:"TextContent"`

	// <p>标题</p>
	Title *string `json:"Title,omitnil,omitempty" name:"Title"`

	// <p>其他信息</p>
	Extra *string `json:"Extra,omitnil,omitempty" name:"Extra"`
}

type LabelResults struct {
	// 场景
	Scene *string `json:"Scene,omitnil,omitempty" name:"Scene"`

	// 建议值
	Suggestion *int64 `json:"Suggestion,omitnil,omitempty" name:"Suggestion"`

	// 标签
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 名称：歌曲名，语种名，说话人名 等
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 得分
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 开始时间
	StartTime *float64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间
	EndTime *float64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type MediaInfo struct {
	// 该字段用于返回传入的媒体文件的编码格式，如wav、mp3、aac、flac、amr、3gp、 m4a、wma、ogg、ape等。
	Codecs *string `json:"Codecs,omitnil,omitempty" name:"Codecs"`

	// 该字段用于返回对传入的流媒体文件进行分片的片段时长，单位为毫秒。**默认值为15秒**，支持用户自定义配置。
	Duration *int64 `json:"Duration,omitnil,omitempty" name:"Duration"`

	// *内测中，敬请期待*
	Width *int64 `json:"Width,omitnil,omitempty" name:"Width"`

	// *内测中，敬请期待*
	Height *int64 `json:"Height,omitnil,omitempty" name:"Height"`

	// *内测中，敬请期待*
	Thumbnail *string `json:"Thumbnail,omitnil,omitempty" name:"Thumbnail"`
}

type MoanResult struct {
	// 固定取值为Moan（呻吟/娇喘），如音频中无复杂类型「MoanResult」的返回则代表该音频中无呻吟/娇喘相关违规内容；
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 机器判断当前分类的置信度，取值范围：0~100。分数越高，表示越有可能属于当前分类。
	// （如：Moan 99，则该样本属于呻吟/娇喘的置信度非常高。）
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 建议您拿到判断结果后的执行操作。
	// 建议值，Block：建议屏蔽，Review：建议复审，Pass：建议通过
	Suggestion *string `json:"Suggestion,omitnil,omitempty" name:"Suggestion"`

	// 违规事件开始时间，单位为秒（s）；
	StartTime *float64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 违规事件结束时间，单位为秒（s）；
	EndTime *float64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// 该字段用于返回当前标签（Lable）下的二级标签。
	SubLabel *string `json:"SubLabel,omitnil,omitempty" name:"SubLabel"`
}

type Position struct {
	// 关键词起始位置
	Start *int64 `json:"Start,omitnil,omitempty" name:"Start"`

	// 关键词结束位置
	End *int64 `json:"End,omitnil,omitempty" name:"End"`
}

type RecognitionResult struct {
	// 可能的取值有：Teenager 、Gender
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 识别标签列表
	Tags []*Tag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type Sentence struct {
	// ASR句子
	Text *string `json:"Text,omitnil,omitempty" name:"Text"`

	// 起始时间
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type SpeakerResults struct {
	// <p>标签</p>
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// <p>得分</p>
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// <p>开始时间</p>
	StartTime *float64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p>
	EndTime *float64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type StorageInfo struct {
	// 该字段表示文件访问类型，取值为**URL**（资源链接）和**COS** (腾讯云对象存储)；该字段应当与传入的访问类型相对应，可用于强校验并方便系统快速识别访问地址；若不传入此参数，则默认值为URL，此时系统将自动判定访问地址类型。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 该字段表示文件访问的链接地址，格式为标准URL格式。<br> 备注：当Type为URL时此字段不为空，该参数与BucketInfo参数须传入其中之一
	Url *string `json:"Url,omitnil,omitempty" name:"Url"`

	// 该字段表示文件访问的腾讯云存储桶信息。<br> 备注：当Type为COS时此字段不为空，该参数与Url参数须传入其中之一。
	BucketInfo *BucketInfo `json:"BucketInfo,omitnil,omitempty" name:"BucketInfo"`
}

type Tag struct {
	// 根据Label字段确定具体名称：
	// 当Label 为Teenager 时 Name可能取值有：Teenager 
	// 当Label 为Gender 时 Name可能取值有：Male 、Female
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 置信分：0～100，数值越大表示置信度越高
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 识别开始偏移时间，单位：毫秒
	StartTime *float64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 识别结束偏移时间，单位：毫秒
	EndTime *float64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type TaskData struct {
	// 该字段用于返回音频审核任务数据所对应的数据ID，方便后续查询和管理审核任务。
	DataId *string `json:"DataId,omitnil,omitempty" name:"DataId"`

	// 该字段用于返回音频审核任务所生成的任务ID，用于标识具体审核任务，方便后续查询和管理。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 该字段用于返回所查询内容的任务状态。
	// <br>取值：**FINISH**（任务已完成）、**PENDING** （任务等待中）、**RUNNING** （任务进行中）、**ERROR** （任务出错）、**CANCELLED** （任务已取消）。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 该字段用于返回音频审核任务所对应的任务名称，方便后续查询和管理审核任务。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 该字段用于返回调用音频审核接口时传入的BizType参数，方便数据的辨别和管理。
	BizType *string `json:"BizType,omitnil,omitempty" name:"BizType"`

	// 该字段用于返回调用音频审核接口时输入的音频审核类型，取值为：**AUDIO**（点播音频）和**LIVE_AUDIO**（直播音频），默认值为AUDIO。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 该字段用于返回基于恶意标签的后续操作建议。当您获取到判定结果后，返回值表示系统推荐的后续操作；建议您按照业务所需，对不同违规类型与建议值进行处理。<br>返回值：**Block**：建议屏蔽，**Review** ：建议人工复审，**Pass**：建议通过
	Suggestion *string `json:"Suggestion,omitnil,omitempty" name:"Suggestion"`

	// 输入信息
	MediaInfo *MediaInfo `json:"MediaInfo,omitnil,omitempty" name:"MediaInfo"`

	// 该字段用于返回检测结果所对应的恶意标签。<br>返回值：**Normal**：正常，**Porn**：色情，**Abuse**：谩骂，**Ad**：广告，**Custom**：自定义违规；以及其他令人反感、不安全或不适宜的内容类型。
	Labels []*TaskLabel `json:"Labels,omitnil,omitempty" name:"Labels"`

	// 该字段用于返回被查询任务创建的时间，格式采用 ISO 8601标准。
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// 该字段用于返回被查询任务最后更新时间，格式采用 ISO 8601标准。
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// 任务信息
	InputInfo *InputInfo `json:"InputInfo,omitnil,omitempty" name:"InputInfo"`
}

type TaskFilter struct {
	// 该字段用于传入任务对应的业务类型供筛选器进行筛选。Biztype为策略的具体的编号，用于接口调度，在内容安全控制台中可配置。不同Biztype关联不同的业务场景与审核策略，调用前请确认正确的Biztype。Biztype仅为**数字、字母与下划线的组合**，长度为3-32个字符。<br>备注：在不传入该参数时筛选器默认不筛选业务类型。
	BizType *string `json:"BizType,omitnil,omitempty" name:"BizType"`

	// 该字段用于传入音频审核对应的任务类型供筛选器进行筛选，取值为：**VIDEO**（点播视频审核），**AUDIO**（点播音频审核）， **LIVE_VIDEO**（直播视频审核）, **LIVE_AUDIO**（直播音频审核）。<br>备注：在不传入该参数时筛选器默认不筛选任务类型。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 该字段用于传入音频审核对应的建议操作供筛选器进行筛选，取值为：**Block**：建议屏蔽，**Review**：建议人工复审，**Pass**：建议通过。<br>备注：在不传入该参数时筛选器默认不筛选建议操作。
	Suggestion *string `json:"Suggestion,omitnil,omitempty" name:"Suggestion"`

	// 该字段用于传入审核任务的任务状态供筛选器进行筛选，取值为：**FINISH**（任务已完成）、**PENDING** （任务等待中）、**RUNNING** （任务进行中）、**ERROR** （任务出错）、**CANCELLED** （任务已取消）。<br>备注：在不传入该参数时筛选器默认不筛选任务状态。
	TaskStatus *string `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`
}

type TaskInput struct {
	// 选填参数，该字段表示您为待检测对象分配的数据ID，传入后可方便您对文件进行标识和管理。<br>取值：由英文字母（大小写均可）、数字及四个特殊符号（_，-，@，#）组成，**长度不超过64个字符**。
	DataId *string `json:"DataId,omitnil,omitempty" name:"DataId"`

	// 选填参数，该字段表示音频审核任务所对应的任务名称，方便后续查询和管理审核任务。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 必填参数，该字段表示审核文件的访问参数，用于获取审核媒体文件，该参数内包括访问类型和访问地址。
	Input *StorageInfo `json:"Input,omitnil,omitempty" name:"Input"`
}

type TaskLabel struct {
	// 该字段用于返回检测结果所对应的恶意标签。<br>返回值：**Normal**：正常，**Porn**：色情，**Abuse**：谩骂，**Ad**：广告，**Custom**：自定义违规；以及其他令人反感、不安全或不适宜的内容类型。
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 该字段用于返回当前标签对应的后续操作建议。当您获取到判定结果后，返回值表示系统推荐的后续操作；建议您按照业务所需，对不同违规类型与建议值进行处理。<br>返回值：**Block**：建议屏蔽，**Review** ：建议人工复审，**Pass**：建议通过
	Suggestion *string `json:"Suggestion,omitnil,omitempty" name:"Suggestion"`

	// 该字段用于返回当前标签（Label）下的置信度，取值范围：0（**置信度最低**）-100（**置信度最高** ），越高代表文本越有可能属于当前返回的标签；如：*色情 99*，则表明该文本非常有可能属于色情内容；*色情 0*，则表明该文本不属于色情内容。
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 该字段用于返回当前标签（Lable）下的二级标签。
	SubLabel *string `json:"SubLabel,omitnil,omitempty" name:"SubLabel"`
}

type TaskResult struct {
	// 该字段用于返回创建音频审核任务时在TaskInput结构内传入的DataId，用于标识具体审核任务。
	DataId *string `json:"DataId,omitnil,omitempty" name:"DataId"`

	// 该字段用于返回音频审核任务所生成的任务ID，用于标识具体审核任务，方便后续查询和管理。
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 该字段用于返回任务创建的状态，如返回OK则代表任务创建成功，其他返回值可参考公共错误码。
	Code *string `json:"Code,omitnil,omitempty" name:"Code"`

	// **仅在Code的返回值为错误码时生效**，用于返回错误的详情内容。
	Message *string `json:"Message,omitnil,omitempty" name:"Message"`
}

type TextResult struct {
	// 恶意标签，Normal：正常，Porn：色情，Abuse：谩骂，Ad：广告。
	// 以及其他令人反感、不安全或不适宜的内容类型。
	// 
	// 如音频中无复杂类型「TextResults」的返回则代表该音频中无相关违规内容；
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 命中的关键词，为空则代表该违规内容出自于模型的判断；
	Keywords []*string `json:"Keywords,omitnil,omitempty" name:"Keywords"`

	// 命中关键词库的库标识；
	LibId *string `json:"LibId,omitnil,omitempty" name:"LibId"`

	// 命中关键词库的名字；
	LibName *string `json:"LibName,omitnil,omitempty" name:"LibName"`

	// 机器判断当前分类的置信度，取值范围：0~100。分数越高，表示越有可能属于当前分类。
	// （如：Porn 99，则该样本属于色情的置信度非常高。）
	Score *int64 `json:"Score,omitnil,omitempty" name:"Score"`

	// 建议您拿到判断结果后的执行操作。
	// 建议值，Block：建议屏蔽，Review：建议复审，Pass：建议通过
	Suggestion *string `json:"Suggestion,omitnil,omitempty" name:"Suggestion"`

	// 自定义词库的类型，自定义词库相关的信息可登录控制台中查看；
	// 1：自定义黑白库；
	// 2：公库；
	LibType *int64 `json:"LibType,omitnil,omitempty" name:"LibType"`

	// 该字段用于返回当前标签（Lable）下的二级标签。
	SubLabel *string `json:"SubLabel,omitnil,omitempty" name:"SubLabel"`

	// 该字段用于返回违规文本命中信息
	HitInfos []*HitInfo `json:"HitInfos,omitnil,omitempty" name:"HitInfos"`
}

type TravelResults struct {
	// 一级标签
	Label *string `json:"Label,omitnil,omitempty" name:"Label"`

	// 二级标签
	SubLabel *string `json:"SubLabel,omitnil,omitempty" name:"SubLabel"`

	// 风险等级
	RiskLevel *string `json:"RiskLevel,omitnil,omitempty" name:"RiskLevel"`

	// 出行音频角色
	AudioRole *string `json:"AudioRole,omitnil,omitempty" name:"AudioRole"`

	// 出行语音文本
	AudioText *string `json:"AudioText,omitnil,omitempty" name:"AudioText"`

	// 开始时间
	StartTime *float64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// 结束时间
	EndTime *float64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type User struct {
	// 用户等级，默认0 未知 1 低 2 中 3 高
	//
	// Deprecated: Level is deprecated.
	Level *uint64 `json:"Level,omitnil,omitempty" name:"Level"`

	// 性别 默认0 未知 1 男性 2 女性
	//
	// Deprecated: Gender is deprecated.
	Gender *uint64 `json:"Gender,omitnil,omitempty" name:"Gender"`

	// 年龄 默认0 未知
	//
	// Deprecated: Age is deprecated.
	Age *uint64 `json:"Age,omitnil,omitempty" name:"Age"`

	// 业务用户ID 如填写，会根据账号历史恶意情况，判定消息有害结果，特别是有利于可疑恶意情况下的辅助判断。账号可以填写微信uin、QQ号、微信openid、QQopenid、字符串等。该字段和账号类别确定唯一账号。
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`

	// 手机号
	//
	// Deprecated: Phone is deprecated.
	Phone *string `json:"Phone,omitnil,omitempty" name:"Phone"`

	// 业务用户ID类型 "1-微信uin 2-QQ号 3-微信群uin 4-qq群号 5-微信openid 6-QQopenid 7-其它string"
	//
	// Deprecated: AccountType is deprecated.
	AccountType *string `json:"AccountType,omitnil,omitempty" name:"AccountType"`

	// 用户昵称
	//
	// Deprecated: Nickname is deprecated.
	Nickname *string `json:"Nickname,omitnil,omitempty" name:"Nickname"`

	// 用户头像图片链接
	//
	// Deprecated: HeadUrl is deprecated.
	HeadUrl *string `json:"HeadUrl,omitnil,omitempty" name:"HeadUrl"`

	// 用户简介，长度不超过5000字
	//
	// Deprecated: Desc is deprecated.
	Desc *string `json:"Desc,omitnil,omitempty" name:"Desc"`

	// 群聊场景房间ID
	RoomId *string `json:"RoomId,omitnil,omitempty" name:"RoomId"`

	// 群聊场景群ID
	//
	// Deprecated: GroupId is deprecated.
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 群聊场景群用户数
	//
	// Deprecated: GroupSize is deprecated.
	GroupSize *int64 `json:"GroupSize,omitnil,omitempty" name:"GroupSize"`

	// 消息接收者ID
	//
	// Deprecated: ReceiverId is deprecated.
	ReceiverId *string `json:"ReceiverId,omitnil,omitempty" name:"ReceiverId"`

	// 消息生成时间，毫秒
	//
	// Deprecated: SendTime is deprecated.
	SendTime *string `json:"SendTime,omitnil,omitempty" name:"SendTime"`
}