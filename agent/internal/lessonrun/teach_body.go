package lessonrun

// 乐局文档 teach 讲稿块（532 P3b 引擎侧）：文档里的 teach 内容经 E2 瘦身载荷
// 下发到面板。字段与前端 TeachPayload 逐字对齐；缺席键不出现（fail-honest）。
// 讲稿面不含答案——答案面仍只在 lessonbank 复算载荷（P5 红线下游）。

// TeachScoreRef 是讲稿里的谱例引用（ref + 小节闭区间）。
type TeachScoreRef struct {
	Ref  string `json:"ref"`
	Bars [2]int `json:"bars"`
}

// TeachAudition 是讲稿里的试听条目；AudioFilePath 由引擎按材料音频映射解析后填入
// （解析不到=空，面板如实标注"试听未就绪"）。
type TeachAudition struct {
	Ref           string `json:"ref"`
	Bars          [2]int `json:"bars"`
	ListenFor     string `json:"listen_for,omitempty"`
	AudioFilePath string `json:"audio_file_path,omitempty"`
	// Click 是本试听的 effective 节拍器真值（FIX-AUDITION-CLICK-PER-AUDITION-1）：
	// 装配层按 design auditions[].click（缺省继承节点 click_enabled）算好，面板只读
	// 显示、运行期原样下发。nil=来源未声明（旧课程文档路径）→ 面板不显示 chip。
	Click *bool `json:"click,omitempty"`
	// ClickLocked 是本试听节拍器是否被节点 locks 锁定（FEAT-AUDITION-CLICK-TOGGLE-1；
	// 装配层按节点 locks 含 metronome 计算）。true=面板开关禁用、显示「本步固定」；
	// nil=旧载荷（不显示开关）。
	ClickLocked *bool `json:"click_locked,omitempty"`
}

// TeachImage 是讲稿里的教材页图（相对文档目录的 file + caption；面板经
// /agent/lesson/document/image 端点取图，端点做登记/越界/类型守卫）。
type TeachImage struct {
	File    string `json:"file"`
	Caption string `json:"caption,omitempty"`
}

// TeachBody 是一步的讲稿内容（来自乐局文档 teach 块）。
type TeachBody struct {
	Points         []string        `json:"points,omitempty"`
	Text           string          `json:"text,omitempty"`
	Score          *TeachScoreRef  `json:"score,omitempty"`
	Audition       []TeachAudition `json:"audition,omitempty"`
	Images         []TeachImage    `json:"images,omitempty"`
	ListeningFocus string          `json:"listening_focus,omitempty"`
	CommonMistakes []string        `json:"common_mistakes,omitempty"`
	CheckQuestion  string          `json:"check_question,omitempty"`
}

// SetTeachBodies 注入乐局文档的讲稿内容（step_id → body）。装配侧在启动时从文档
// 读取一次；未注入=沿用 530 的材料切片行为（讲稿卡缺席，不阻断流程）。
func (e *Engine) SetTeachBodies(bodies map[string]TeachBody) {
	if e == nil {
		return
	}
	if len(bodies) == 0 {
		e.teachBodies = nil
		return
	}
	copied := make(map[string]TeachBody, len(bodies))
	for stepID, body := range bodies {
		copied[stepID] = body
	}
	e.teachBodies = copied
}
