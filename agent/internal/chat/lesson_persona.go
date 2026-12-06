package chat

// 537 LEGAME-PERSONA-1：乐局展开人设（工程级画像 + 前置对话）。
//
// 流程（卡 §行为 + decisions/2026-11-28-legame-naming-and-persona-flow.md）：
//   进入已绑定且尚未开始的乐局工程 → Vit 问候（允许直接开始）→ 选聊两句时
//   开启人设对话（两问起步、最多三问、程序执法）→ 用户确认/跳过后才进入
//   乐局内容。问候与人设属于工程前置对话：不推进乐局节点、不启动首节点；
//   已有进度的乐局按原进度恢复（session.json 在场 = flow 视为 done）。
//
// 存储（工程级，与 binding.json/session.json 同目录同隔离键）：
//   `.vit_agent/<project_uuid>/lesson/persona.json`（vit.lesson_persona.v1）。
//   旧状态缺省语义：文件/字段缺失 = 用户称呼「你」、Vit 沿用「Vit」、人设空
//   （乐局默认语气）——不写文件也是合法旧工程状态，零迁移。
//
// 执法（程序，不靠模型自觉）：
//   - 每次只发一条问题（asked_text 单值，刷新/重连复用同一已发文本）；
//   - 最多三问（asked_count >= 3 封顶：下一答必完结）；
//   - 用户一次说齐（首答已含人设线索）直接采用并开始；
//   - 跳过 = 已收集信息 + 默认值；
//   - 问候与人设对话零课程写入（本文件不触 lessonRun 写面）。
//
// 注入（有界字段，additive）：后续工程聊天 requestContext["lesson_persona"]；
// C 层节点开场白（lesson_opener.go）消费同一份画像并把它计入缓存键——画像
// 变化后开场白按对应画像重新生成。画像只影响称呼、语气、措辞；课程状态、
// 判分、动作授权、工具规则由现有机制决定。
//
// LLM 现场组织问句：env VIT_LESSON_PERSONA_LLM（默认关，沿 C 层开关做法）；
// 引擎沿 automationClarifyHandoffEngine；失败/超时/关闭回退 8 条已审核预设
// 随机抽取（注入缝 lessonPersonaPickPreset 供测试钉死）。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"vit-daw-agent/internal/lessondoc"
	"vit-daw-agent/internal/llm"
	"vit-daw-agent/internal/projectstore"
)

const (
	// lessonPersonaSchemaVersion 是工程级画像持久化版本（restore/加载兼容依据）。
	lessonPersonaSchemaVersion = "vit.lesson_persona.v1"
	// lessonPersonaFileName 与 binding.json / session.json 并列。
	lessonPersonaFileName = "persona.json"

	// 画像状态闭集：default=未收集（旧工程/跳过），collected=已收集。
	lessonPersonaStatusDefault   = "default"
	lessonPersonaStatusCollected = "collected"

	// flow 阶段闭集（terminal=done）。
	lessonPersonaStageGreeting = "greeting"
	lessonPersonaStageQName    = "q_name"
	lessonPersonaStageQPersona = "q_persona"
	lessonPersonaStageQClarify = "q_clarify"
	lessonPersonaStageDone     = "done"

	// 已发问题类别闭集。
	lessonPersonaAskedName    = "name"
	lessonPersonaAskedPersona = "persona"
	lessonPersonaAskedClarify = "clarify"

	// 收口途径闭集（completed_via；additive）。
	lessonPersonaCompletedViaSkip = "skip"

	// 程序执法上限（卡 §行为 2：两问起步，最多三问）。
	lessonPersonaQuestionMax = 3

	// 有界注入/持久化上限（保留用户原意的前提下防长文灌入上下文）。
	lessonPersonaTextMax    = 160 // persona_text（保留原意的短描述）
	lessonPersonaAddressMax = 16  // 双向称呼
	lessonPersonaAnswerMax  = 240 // 答案原文进入 LLM 现场组织的有界截断
	lessonPersonaQuoteMax   = 12  // 澄清问引用用户原话的片段长度
)

// lessonPersonaFlow 是前置对话推进状态（持久化；asked_text 供刷新/重连复用）。
type lessonPersonaFlow struct {
	Stage      string `json:"stage"`
	AskedText  string `json:"asked_text,omitempty"`
	AskedKind  string `json:"asked_kind,omitempty"`
	AskedCount int    `json:"asked_count,omitempty"`
	UpdatedAt  string `json:"updated_at,omitempty"`
}

// lessonPersona 是工程级双向称呼 + 简短人设（JSON 往返即持久化）。
type lessonPersona struct {
	SchemaVersion string            `json:"schema_version"`
	UserAddress   string            `json:"user_address,omitempty"` // Vit 对学生的称呼；空=「你」
	VitAddress    string            `json:"vit_address,omitempty"`  // 学生给 Vit 的称呼；空=「Vit」
	PersonaText   string            `json:"persona_text,omitempty"` // 保留用户原意的人设短描述；空=乐局默认语气
	Status        string            `json:"status"`
	// CompletedVia 记录收口途径（additive；skip=用户跳过时用已收集信息+默认值
	// 收口——下游注入与 C 层开场白照常消费这份部分画像；空=非跳过收口）。
	CompletedVia string            `json:"completed_via,omitempty"`
	UpdatedAt    string            `json:"updated_at,omitempty"`
	Flow         lessonPersonaFlow `json:"flow"`
}

// lessonPersonaMu 串行化「读-改-写」（demo 规模全锁足够；跨工程共用一把）。
var lessonPersonaMu sync.Mutex

// lessonPersonaIdentity 是当前工程身份解析缝（生产=harness.CurrentProjectIdentity；
// 测试注入桩，避免整装 harness）。chat 拦截面与上下文注入共用。
var lessonPersonaIdentity = func(s *Server, ctx context.Context) (string, string) {
	if s == nil || s.harness == nil {
		return "", ""
	}
	return s.harness.CurrentProjectIdentity(ctx)
}

// ---- 路径与存取（工程 UUID 目录隔离；复用 lessondoc 的原子写款式） ----

func lessonPersonaPath(projectPath, projectUUID string) (string, error) {
	roots, err := projectstore.Resolve(projectPath, projectUUID)
	if err != nil {
		return "", err
	}
	return filepath.Join(roots.Agent, lessondoc.LessonDirName, lessonPersonaFileName), nil
}

// loadLessonPersona 读工程画像。缺文件 = 旧工程合法态（零值 + 默认 flow，由
// effectiveLessonPersonaFlow 按 session 在场与否推导）；损坏/不可解析 = 按缺省
// 画像继续（fail-soft：画像只影响表达，坏文件不得阻断乐局对话），调用方自定
// 是否记日志。
func loadLessonPersona(projectPath, projectUUID string) lessonPersona {
	empty := lessonPersona{SchemaVersion: lessonPersonaSchemaVersion, Status: lessonPersonaStatusDefault}
	path, err := lessonPersonaPath(projectPath, projectUUID)
	if err != nil || path == "" {
		return empty
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return empty
	}
	var persona lessonPersona
	if err := json.Unmarshal(data, &persona); err != nil {
		return empty
	}
	if persona.Status != lessonPersonaStatusCollected {
		persona.Status = lessonPersonaStatusDefault
	}
	return persona
}

// saveLessonPersona 原子写穿画像（同目录临时文件 + rename；lessondoc 同款）。
func saveLessonPersona(projectPath, projectUUID string, persona lessonPersona) error {
	path, err := lessonPersonaPath(projectPath, projectUUID)
	if err != nil || path == "" {
		return fmt.Errorf("lesson persona: resolve path: %w", err)
	}
	persona.SchemaVersion = lessonPersonaSchemaVersion
	persona.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	data, err := json.MarshalIndent(persona, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if err := temp.Chmod(0o600); err != nil {
		_ = temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(tempName, path)
}

// effectiveLessonPersonaFlow 解析当前生效阶段：乐局会话已在场（已开始/有进度）
// → done（进度恢复优先，问候与人设只属于尚未开始的乐局）；否则用持久化阶段，
// 无记录 = greeting（首次进入）。
func effectiveLessonPersonaFlow(persona lessonPersona, lessonStarted bool) lessonPersonaFlow {
	if lessonStarted {
		return lessonPersonaFlow{Stage: lessonPersonaStageDone}
	}
	if persona.Flow.Stage != "" {
		return persona.Flow
	}
	return lessonPersonaFlow{Stage: lessonPersonaStageGreeting}
}

// lessonPersonaStarted 报告该工程的乐局会话是否已在场（只读 lessonRun.State）。
// 引擎缺失/读取失败 = 按未开始处理（问候门是增强面，不因读失败而放行错误回复）。
func (s *Server) lessonPersonaStarted(projectPath, projectUUID string) bool {
	if s == nil || s.lessonRun == nil {
		return false
	}
	receipt, err := s.lessonRun.State(projectPath, projectUUID)
	if err != nil || receipt == nil {
		return false
	}
	return receipt.Exists
}

// ---- 展示缺省（回执与模板统一出口） ----

func lessonPersonaUserDisplay(persona lessonPersona) string {
	if user := strings.TrimSpace(persona.UserAddress); user != "" {
		return user
	}
	return "你"
}

func lessonPersonaVitDisplay(persona lessonPersona) string {
	if vit := strings.TrimSpace(persona.VitAddress); vit != "" {
		return vit
	}
	return "Vit"
}

// ---- 确定性抽取（启发式闭集；抽不到 = 保留缺省，不猜） ----

var (
	lessonPersonaNameRunes = regexp.MustCompile(`^[^\s，。！？,.!?;；、"']+$`)
	// 学生自称：叫我X / 称呼我X / 我叫X / 我是X。捕获排除代词起头（「我叫你阿维」
	// 不得把「你阿维」当学生称呼——那是对 Vit 的命名，归 vit 模式）。
	lessonUserAddressPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?:叫|称呼)(?:我|咱)\s*([^\s，。！？,.!?;；、"']{1,8})`),
		regexp.MustCompile(`我(?:叫|是)\s*([^\s，。！？,.!?;；、"']{1,8})`),
	}
	// 学生给 Vit 的称呼：叫你X / 称呼你X / 你叫X / 你是X。
	lessonVitAddressPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?:叫|称呼)\s*你\s*([^\s，。！？,.!?;；、"']{1,8})`),
		regexp.MustCompile(`你(?:叫|是)\s*([^\s，。！？,.!?;；、"']{1,8})`),
	}
	// 捕获后去除的口语尾缀（「叫我小林就行」→ 小林）。
	lessonAddressTrailingFillers = []string{"就行", "就好", "吧", "啦", "哦", "呀", "哈", "了", "呗", "嘛", "呢", "啊", "就好嘞"}
	lessonAddressPronounHeads    = []string{"你", "我", "他", "她", "它", "这", "那"}
)

// extractLessonAddress 按 patterns 抽称呼；抽不到/非法 = ""（保留缺省）。
func extractLessonAddress(text string, patterns []*regexp.Regexp) string {
	for _, pattern := range patterns {
		match := pattern.FindStringSubmatch(text)
		if len(match) < 2 {
			continue
		}
		name := strings.TrimSpace(match[1])
		for trimmed := true; trimmed && name != ""; {
			trimmed = false
			for _, filler := range lessonAddressTrailingFillers {
				if strings.HasSuffix(name, filler) && len([]rune(name)) > len([]rune(filler)) {
					name = strings.TrimSuffix(name, filler)
					trimmed = true
				}
			}
		}
		runes := []rune(name)
		if len(runes) == 0 || len(runes) > lessonPersonaAddressMax {
			continue
		}
		if !lessonPersonaNameRunes.MatchString(name) {
			continue
		}
		head := string(runes[0])
		pronoun := false
		for _, p := range lessonAddressPronounHeads {
			if head == p {
				pronoun = true
				break
			}
		}
		if pronoun {
			continue
		}
		return name
	}
	return ""
}

// lessonPersonaHintTokens 是「首答已给出人设」的确定性线索词（卡 §行为 2：
// 首问答复已给出人设时直接采用；「说话直点」「别太客套」等表达偏好计入）。
var lessonPersonaHintTokens = []string{
	"像", "朋友", "老师", "搭档", "口吻", "语气", "说话", "性格", "客套", "幽默",
	"严肃", "活泼", "温柔", "随意", "轻松", "风格", "直点", "直些", "话直", "别太",
	"正经", "健谈", "话少", "高冷",
}

func lessonPersonaMentioned(text string) bool {
	for _, token := range lessonPersonaHintTokens {
		if strings.Contains(text, token) {
			return true
		}
	}
	return false
}

// 跳过/直接开始的确定性词形（闭集；拦截面只在这些词形上收口）。
var (
	lessonPersonaSkipWords = map[string]bool{
		"跳过": true, "跳过吧": true, "不用了": true, "不用问": true, "别问了": true,
		"直接开始": true, "直接开始吧": true, "就这样": true, "就这样吧": true, "开始吧": true,
	}
	lessonPersonaStartWords = map[string]bool{
		"直接开始": true, "直接开始吧": true, "开始吧": true, "开始": true,
	}
	lessonPersonaChatFirstWords = map[string]bool{
		"先聊两句": true, "聊两句": true, "先聊聊": true, "聊聊": true, "随便聊聊": true,
		"先聊会": true, "先聊会儿": true, "先聊两句吧": true,
	}
)

// ---- 问句文本（Q1/Q3 确定性模板；Q2 预设随机 + LLM 现场组织回退） ----

// lessonPersonaNameQuestion 是第一问（自然交换称呼；卡 §行为 2 示例原文）。
func lessonPersonaNameQuestion(persona lessonPersona) string {
	return fmt.Sprintf("先自我介绍一下：我叫%s，你也可以给我起个名字。我怎么称呼你？", lessonPersonaVitDisplay(persona))
}

// lessonPersonaPresetQuestions 是卡面 8 条已审核预设（原文，不得改写）。
var lessonPersonaPresetQuestions = []string{
	"这局，你想跟什么样的人聊音乐？",
	"这局里，你希望我是个什么样的搭档？",
	"聊音乐的时候，你跟什么样的人最聊得来？",
	"要是咱们坐在一块儿聊音乐，你希望坐你旁边的是个什么样的人？",
	"这局你想让我带点什么性格？",
	"这局跟我聊天，你希望是个什么感觉？",
	"你想把我当成什么样的人，跟你一起聊这段音乐？",
	"什么样的人跟你聊音乐，你会觉得特别合拍？",
}

// lessonPersonaPickPreset 是预设随机抽取缝（测试钉死；生产=均匀随机）。
var lessonPersonaPickPreset = func() string {
	return lessonPersonaPresetQuestions[rand.Intn(len(lessonPersonaPresetQuestions))]
}

// lessonPersonaClarifyQuestion 是第三问（只在答案过短/含糊时使用；引用原话片段）。
func lessonPersonaClarifyQuestion(answer string) string {
	quote := []rune(strings.TrimSpace(answer))
	if len(quote) > lessonPersonaQuoteMax {
		quote = quote[:lessonPersonaQuoteMax]
	}
	if len(quote) == 0 {
		return "想让我是什么样的人，一句就行——比如「像个说话很直的朋友」。"
	}
	return fmt.Sprintf("你说的「%s」，是希望我照这个感觉来，还是想再调一调？一句就行。", string(quote))
}

// lessonPersonaVagueAnswer 报告答案是否含糊（≤3 个有效汉字 → 允许一次澄清问）。
func lessonPersonaVagueAnswer(answer string) bool {
	runes := []rune(strings.TrimSpace(answer))
	count := 0
	for _, r := range runes {
		if r < 128 || !isLessonPersonaIgnorableRune(r) {
			count++
		}
	}
	return count <= 3
}

func isLessonPersonaIgnorableRune(r rune) bool {
	switch r {
	case '。', '！', '？', '，', '、', ' ', '　', '吧', '啦', '哦', '呀', '哈', '了', '呗', '嘛', '呢', '啊':
		return true
	}
	return false
}

// ---- 流程推进（读-改-写全在 lessonPersonaMu 内；每次至多发一问） ----

// lessonPersonaAdvance 是单步推进结果（回执/拦截共用）。
type lessonPersonaAdvance struct {
	Persona lessonPersona
	Flow    lessonPersonaFlow
	// Reply 是 Vit 本轮要说的话（下一问或完结确认；""=无话可说）。
	Reply string
	// Asked 报告本轮是否新发了一问。
	Asked bool
}

func lessonPersonaComplete(persona lessonPersona) lessonPersonaAdvance {
	persona.Flow = lessonPersonaFlow{Stage: lessonPersonaStageDone, AskedCount: persona.Flow.AskedCount}
	return lessonPersonaAdvance{Persona: persona, Flow: persona.Flow, Reply: lessonPersonaCompletionReply(persona)}
}

// lessonPersonaCompleteWithGathered 跳过收口（卡面行为 2：「用户跳过时使用已有
// 信息和默认值」）。有任一非缺省段（双向称呼/人设）→ status=collected 且
// completed_via=skip——下游注入与 C 层开场白照常消费这份部分画像；什么都没说
// → 仍是纯默认值（status=default，注入门不写键）。
func lessonPersonaCompleteWithGathered(persona lessonPersona) lessonPersonaAdvance {
	if strings.TrimSpace(persona.UserAddress) != "" || strings.TrimSpace(persona.VitAddress) != "" || strings.TrimSpace(persona.PersonaText) != "" {
		persona.Status = lessonPersonaStatusCollected
		persona.CompletedVia = lessonPersonaCompletedViaSkip
	}
	return lessonPersonaComplete(persona)
}

// lessonPersonaNormalizeUtterance 封闭词形比对前的归一化：去首尾空白与句末标点
// （。！？!?；;、，,~～…）。「直接开始吧。」原样比对拦不到 → 问候门停住（537
// 返工 R3）。只作用于词形匹配；作答原文/抽取/人设存储仍用未归一化文本（保留原意）。
func lessonPersonaNormalizeUtterance(text string) string {
	trimmed := strings.TrimSpace(text)
	for changed := true; changed && trimmed != ""; {
		changed = false
		for _, mark := range []rune("。！？!?；;、，,~～…") {
			if strings.HasSuffix(trimmed, string(mark)) {
				trimmed = strings.TrimSuffix(trimmed, string(mark))
				changed = true
			}
		}
	}
	return trimmed
}

func lessonPersonaCompletionReply(persona lessonPersona) string {
	return fmt.Sprintf("妥了，%s——那咱们开始这一局。", lessonPersonaUserDisplay(persona))
}

// lessonPersonaAskNext 推进到下一问（程序执法：asked_count 封顶即完结）。
// kind∈{name, persona, clarify}；llmQuestion 为空时按类别回退确定性文本。
func lessonPersonaAskNext(persona lessonPersona, kind, question string) lessonPersonaAdvance {
	next := persona
	next.Flow.Stage = map[string]string{
		lessonPersonaAskedName:    lessonPersonaStageQName,
		lessonPersonaAskedPersona: lessonPersonaStageQPersona,
		lessonPersonaAskedClarify: lessonPersonaStageQClarify,
	}[kind]
	next.Flow.AskedText = question
	next.Flow.AskedKind = kind
	next.Flow.AskedCount = persona.Flow.AskedCount + 1
	return lessonPersonaAdvance{Persona: next, Flow: next.Flow, Reply: question, Asked: true}
}

// lessonPersonaProcessAnswer 处理学生对当前问题的回答（skip=true=跳过）。
// 返回推进结果；调用方负责落盘。前置条件：flow 阶段 ∈ {q_name,q_persona,q_clarify}。
func (s *Server) lessonPersonaProcessAnswer(persona lessonPersona, flow lessonPersonaFlow, text string, skip bool) lessonPersonaAdvance {
	trimmed := strings.TrimSpace(text)
	if skip || lessonPersonaSkipWords[lessonPersonaNormalizeUtterance(trimmed)] {
		// 跳过 = 用已收集的部分信息 + 默认值收口（R1）；词形比对带标点归一化（R3）。
		return lessonPersonaCompleteWithGathered(persona)
	}
	switch flow.Stage {
	case lessonPersonaStageQName:
		// 第一问：交换称呼。抽不到的保留缺省（沿用 Vit / 「你」）。
		if name := extractLessonAddress(trimmed, lessonUserAddressPatterns); name != "" {
			persona.UserAddress = name
		}
		if vit := extractLessonAddress(trimmed, lessonVitAddressPatterns); vit != "" {
			persona.VitAddress = vit
		}
		// 一次说齐：首答已给出人设 → 直接采用并开始（第三问不问）。
		if lessonPersonaMentioned(trimmed) {
			persona.PersonaText = truncateLessonRunes(trimmed, lessonPersonaTextMax)
			persona.Status = lessonPersonaStatusCollected
			return lessonPersonaComplete(persona)
		}
		return s.lessonPersonaAskPersonaQuestion(persona, trimmed)
	case lessonPersonaStageQPersona:
		// 第二问：答案即人设原文（保留原意；空答=跳过等价）。
		if trimmed == "" {
			return lessonPersonaComplete(persona)
		}
		persona.PersonaText = truncateLessonRunes(trimmed, lessonPersonaTextMax)
		persona.Status = lessonPersonaStatusCollected
		// 含糊答案且还有问额 → 一次澄清问（第三问；程序执法上限内）。
		if flow.AskedCount < lessonPersonaQuestionMax && lessonPersonaVagueAnswer(trimmed) {
			return s.lessonPersonaAskClarifyQuestion(persona, trimmed)
		}
		return lessonPersonaComplete(persona)
	case lessonPersonaStageQClarify:
		// 第三问：澄清补语并入人设（保留原意）；空答=用已有信息完结。
		if trimmed != "" {
			merged := strings.TrimSpace(persona.PersonaText + "；" + trimmed)
			persona.PersonaText = truncateLessonRunes(merged, lessonPersonaTextMax)
			persona.Status = lessonPersonaStatusCollected
		}
		return lessonPersonaComplete(persona)
	}
	return lessonPersonaComplete(persona)
}

// lessonPersonaAskPersonaQuestion 问人设主问题（第二问）：LLM 现场组织（开启且
// 可用）→ 失败/超时/关闭回退预设随机。asked_count 封顶执法（防御；正常流在
// q_name 后 asked_count=1，这里问出第二问）。
func (s *Server) lessonPersonaAskPersonaQuestion(persona lessonPersona, priorAnswer string) lessonPersonaAdvance {
	if persona.Flow.AskedCount >= lessonPersonaQuestionMax {
		return lessonPersonaComplete(persona)
	}
	question := ""
	if lessonPersonaLLMEnabled() {
		question = s.lessonPersonaLLMQuestion(priorAnswer, "")
	}
	if question == "" {
		question = lessonPersonaPickPreset()
	}
	return lessonPersonaAskNext(persona, lessonPersonaAskedPersona, question)
}

// lessonPersonaAskClarifyQuestion 问澄清（第三问，只在第二问答案含糊时使用）：
// LLM 围绕原话组织 → 失败/关闭回退确定性模板（引用原话片段）。
func (s *Server) lessonPersonaAskClarifyQuestion(persona lessonPersona, priorAnswer string) lessonPersonaAdvance {
	if persona.Flow.AskedCount >= lessonPersonaQuestionMax {
		return lessonPersonaComplete(persona)
	}
	question := ""
	if lessonPersonaLLMEnabled() {
		question = s.lessonPersonaLLMQuestion(priorAnswer, lessonPersonaAskedClarify)
	}
	if question == "" {
		question = lessonPersonaClarifyQuestion(priorAnswer)
	}
	return lessonPersonaAskNext(persona, lessonPersonaAskedClarify, question)
}

// ---- LLM 现场组织问句（VIT_LESSON_PERSONA_LLM；失败回退预设） ----

const lessonPersonaLLMEnvVar = "VIT_LESSON_PERSONA_LLM"

// lessonPersonaLLMTimeout 是「现场组织问句」的单次总预算（沿 C 层 2.5s 做法）。
// 变量形态便于测试注入。
var lessonPersonaLLMTimeout = 2500 * time.Millisecond

const lessonPersonaLLMSystemPrompt = `你是 Vit，一位陪学生聊音乐的乐局搭档。学生刚回答了你的称呼/人设话题。

只输出你对下一句人设问题的原话：1 句口语短句，最多 40 个汉字，句末标点 ≤1。
要接着学生刚说的话组织（围绕还没说清的部分问），不要重复已经给出的信息。
不要列表、不要标题、不要引号包裹、不要解释。`

const (
	lessonPersonaLLMMinRunes     = 8
	lessonPersonaLLMMaxRunes     = 60
	lessonPersonaLLMMaxSentences = 1
)

func lessonPersonaLLMEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(lessonPersonaLLMEnvVar))) {
	case "1", "true", "on", "yes":
		return true
	}
	return false
}

// lessonPersonaLLMQuestion 让模型接着用户刚说的话组织一句人设问题（kind=
// "clarify" 时组织澄清问）。任何失败/超时/校验不过 = ""（调用方回退预设）。
func (s *Server) lessonPersonaLLMQuestion(priorAnswer, kind string) string {
	if s == nil || s.llm == nil {
		return ""
	}
	cfg, ok := lessonOpenerResolveEngine(s)
	if !ok {
		return ""
	}
	var b strings.Builder
	b.WriteString("学生刚说的话：")
	if prior := strings.TrimSpace(priorAnswer); prior != "" {
		b.WriteString(truncateLessonRunes(prior, lessonPersonaAnswerMax))
	} else {
		b.WriteString("（还没说）")
	}
	if kind == lessonPersonaAskedClarify {
		b.WriteString("\n请围绕学生这句话里还没说清的语气/人设部分，问一句澄清。")
	} else {
		b.WriteString("\n请问出人设主问题（这局希望 Vit 像什么样的人/什么口吻），不要重复学生已给出的称呼信息。")
	}
	callCtx, cancel := context.WithTimeout(context.Background(), lessonPersonaLLMTimeout)
	defer cancel()
	resp, err := s.llm.CompleteRequest(callCtx, cfg, llm.Request{
		Messages: []llm.Message{
			{Role: "system", Content: lessonPersonaLLMSystemPrompt},
			{Role: "user", Content: b.String()},
		},
		Metadata:             llm.RequestMetadata{Source: "lesson_persona"},
		MaxOutputTokens:      120,
		Timeout:              lessonPersonaLLMTimeout,
		TimeoutIsTotalBudget: true,
	})
	if err != nil {
		return ""
	}
	return validateLessonPersonaQuestion(resp.Text)
}

// validateLessonPersonaQuestion 校验现场问句形状（1 句口语短句）；不过 = ""。
func validateLessonPersonaQuestion(raw string) string {
	text := strings.TrimSpace(raw)
	if text == "" {
		return ""
	}
	runes := []rune(text)
	if len(runes) < lessonPersonaLLMMinRunes || len(runes) > lessonPersonaLLMMaxRunes {
		return ""
	}
	if strings.Count(text, "\n") > 0 {
		return ""
	}
	if strings.Count(text, "。")+strings.Count(text, "！")+strings.Count(text, "？") != lessonPersonaLLMMaxSentences {
		return ""
	}
	for _, marker := range []string{"#", "- ", "*", "|", "「", "」"} {
		if strings.Contains(text, marker) {
			return ""
		}
	}
	return text
}

// ---- HTTP 读面（GET /agent/lesson/persona） ----

type lessonPersonaReceipt struct {
	OK          bool           `json:"ok"`
	ProjectPath string         `json:"project_path"`
	ProjectUUID string         `json:"project_uuid"`
	Started     bool           `json:"started"`
	Persona     map[string]any `json:"persona"`
	Flow        map[string]any `json:"flow"`
	Error       map[string]any `json:"error,omitempty"`
}

// handleLessonPersona 实现 GET /agent/lesson/persona（只读回执；会话面问候门
// 数据源）。身份取 query（与 /agent/lesson/state 同型）。读取失败/损坏按缺省
// 画像返回（fail-soft，不 500 打断会话面）。
func (s *Server) handleLessonPersona(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "GET required"}})
		return
	}
	projectPath := strings.TrimSpace(r.URL.Query().Get("project_path"))
	projectUUID := strings.TrimSpace(r.URL.Query().Get("project_uuid"))
	if projectPath == "" || projectUUID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": map[string]any{"code": "invalid_input", "message": "project_path and project_uuid required"}})
		return
	}
	lessonPersonaMu.Lock()
	persona := loadLessonPersona(projectPath, projectUUID)
	started := s.lessonPersonaStarted(projectPath, projectUUID)
	lessonPersonaMu.Unlock()
	flow := effectiveLessonPersonaFlow(persona, started)
	writeJSON(w, http.StatusOK, lessonPersonaReceipt{
		OK:          true,
		ProjectPath: projectPath,
		ProjectUUID: projectUUID,
		Started:     started,
		Persona: map[string]any{
			"user_address": lessonPersonaUserDisplay(persona),
			"vit_address":  lessonPersonaVitDisplay(persona),
			"persona_text": persona.PersonaText,
			"status":       persona.Status,
			"is_default":   persona.Status != lessonPersonaStatusCollected,
		},
		Flow: map[string]any{
			"stage":       flow.Stage,
			"asked_text":  flow.AskedText,
			"asked_kind":  flow.AskedKind,
			"asked_count": flow.AskedCount,
		},
	})
}

// ---- chat 拦截面（goalrunner_chat.go 插点；deterministic agent face） ----

// handleLessonPersonaChat 是乐局前置对话的确定性 chat 面：问候选词收口 + 问题
// 期作答收口。与 handleEduJamChat 同姿态（零路由改动、不偷普通会话轮）：
//   - greeting 阶段只吃封闭选词（直接开始/先聊两句…）；其余文本原样放行；
//   - q_* 阶段任意文本=当前问题的答案（跳过词闭集收口；此时对话已被本面持有）；
//   - done（乐局已开始/画像已收）→ not-handled，普通工程聊天照常。
func (s *Server) handleLessonPersonaChat(ctx context.Context, conversationID, mode, text string, chatContext map[string]any) (ChatResponse, bool) {
	if s == nil || s.lessonRun == nil {
		return ChatResponse{}, false
	}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return ChatResponse{}, false
	}
	projectPath, projectUUID := lessonPersonaIdentity(s, ctx)
	if projectPath == "" || projectUUID == "" {
		return ChatResponse{}, false
	}
	// 只挂乐局工程：binding 不在案 = 普通工程零行为差异（§11 兼容义务）。
	root, err := lessondoc.ResolveAgentRoot(projectPath, projectUUID)
	if err != nil {
		return ChatResponse{}, false
	}
	if _, bound, bindErr := lessondoc.LoadBinding(root); bindErr != nil || !bound {
		return ChatResponse{}, false
	}
	lessonPersonaMu.Lock()
	persona := loadLessonPersona(projectPath, projectUUID)
	started := s.lessonPersonaStarted(projectPath, projectUUID)
	flow := effectiveLessonPersonaFlow(persona, started)

	var advance lessonPersonaAdvance
	switch flow.Stage {
	case lessonPersonaStageGreeting:
		// 词形比对带归一化（R3）：「直接开始吧。」「先聊两句？」都能拦到；非封闭
		// 词形仍原样放行（不偷普通会话轮）。
		utterance := lessonPersonaNormalizeUtterance(trimmed)
		if lessonPersonaStartWords[utterance] {
			// 直接开始：默认画像收口（问候期无已收集段 = default；不问任何问题）。
			advance = lessonPersonaComplete(persona)
		} else if lessonPersonaChatFirstWords[utterance] {
			advance = lessonPersonaAskNext(persona, lessonPersonaAskedName, lessonPersonaNameQuestion(persona))
		} else {
			lessonPersonaMu.Unlock()
			return ChatResponse{}, false // 问候期普通轮放行（不偷会话轮）
		}
	case lessonPersonaStageQName, lessonPersonaStageQPersona, lessonPersonaStageQClarify:
		advance = s.lessonPersonaProcessAnswer(persona, flow, trimmed, false)
	default: // done
		lessonPersonaMu.Unlock()
		return ChatResponse{}, false
	}
	if saveErr := saveLessonPersona(projectPath, projectUUID, advance.Persona); saveErr != nil && s.logger != nil {
		// 落盘失败：本轮回话照常（推进在内存已完成的部分不回滚——下一轮以盘上
		// 状态为准重放；画像只影响表达，不因写失败阻断乐局）。
		s.logger.Warn("[lesson-persona] persona save failed (turn reply stands): %v", saveErr)
	}
	lessonPersonaMu.Unlock()

	base := s.eduJamBaseResponse(conversationID, mode)
	base.Reply = advance.Reply
	base.Workflow = "lesson_persona"
	switch {
	case advance.Asked:
		base.StopReason = "lesson_persona_question"
	case flow.Stage == lessonPersonaStageGreeting:
		base.StopReason = "lesson_persona_greeting_choice"
	default:
		base.StopReason = "lesson_persona_completed"
	}
	base.WorkflowData = map[string]any{
		"schema_version": lessonPersonaSchemaVersion,
		"stage":          advance.Flow.Stage,
		"asked_count":    advance.Flow.AskedCount,
		"persona_status": advance.Persona.Status,
		"user_address":   lessonPersonaUserDisplay(advance.Persona),
		"vit_address":    lessonPersonaVitDisplay(advance.Persona),
	}
	return base, true
}

// ---- 有界注入（工程聊天上下文 + C 层开场白共用一份画像） ----

// lessonPersonaContextKey 是注入后续工程聊天的 additive 上下文键。
const lessonPersonaContextKey = "lesson_persona"

// injectLessonPersonaContext 在工程聊天轮写入有界画像字段（additive；仅在画像
// 已收集时写入——缺省画像=现有行为，注入缺省值只会稀释上下文）。已存在不覆盖。
func (s *Server) injectLessonPersonaContext(ctx context.Context, requestContext map[string]any) {
	if s == nil || requestContext == nil {
		return
	}
	if _, exists := requestContext[lessonPersonaContextKey]; exists {
		return
	}
	projectPath, projectUUID := lessonPersonaIdentity(s, ctx)
	if projectPath == "" || projectUUID == "" {
		return
	}
	persona := loadLessonPersona(projectPath, projectUUID)
	if persona.Status != lessonPersonaStatusCollected {
		return
	}
	requestContext[lessonPersonaContextKey] = map[string]any{
		"schema_version": lessonPersonaSchemaVersion,
		"user_address":   truncateLessonRunes(lessonPersonaUserDisplay(persona), lessonPersonaAddressMax),
		"vit_address":    truncateLessonRunes(lessonPersonaVitDisplay(persona), lessonPersonaAddressMax),
		"persona_text":   truncateLessonRunes(persona.PersonaText, lessonPersonaTextMax),
		"render_note":    "画像只影响称呼、语气、措辞；课程状态、判分、动作授权与工具规则由现有机制决定",
	}
}

// lessonPersonaDigest 是画像内容指纹（C 层开场白缓存键成分：画像变化 → 新键）。
func lessonPersonaDigest(persona lessonPersona) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{
		lessonPersonaUserDisplay(persona),
		lessonPersonaVitDisplay(persona),
		persona.PersonaText,
	}, "\x1f")))
	return hex.EncodeToString(sum[:8])
}

// lessonPersonaOpenerSystemPrompt 把画像并入 C 层开场白 system prompt（additive
// 后缀；只影响称呼与口吻，不改材料使用/禁用词等既有规则）。非空段才并入；
// 各段注入前重申有界截断（防手改 persona.json 越界灌prompt，537 返工 R4）。
func lessonPersonaOpenerSystemPrompt(base string, persona lessonPersona) string {
	parts := make([]string, 0, 3)
	if user := truncateLessonRunes(strings.TrimSpace(persona.UserAddress), lessonPersonaAddressMax); user != "" {
		parts = append(parts, fmt.Sprintf("学生的称呼是「%s」，开场话里按这个称呼叫学生", user))
	}
	if vit := truncateLessonRunes(strings.TrimSpace(persona.VitAddress), lessonPersonaAddressMax); vit != "" {
		parts = append(parts, fmt.Sprintf("你在这局的名字是「%s」", vit))
	}
	if text := truncateLessonRunes(strings.TrimSpace(persona.PersonaText), lessonPersonaTextMax); text != "" {
		parts = append(parts, fmt.Sprintf("这局的人设：%s——开场话按这个人设的口吻来说", text))
	}
	if len(parts) == 0 {
		return base
	}
	return base + "\n\n本局称呼与人设（工程级画像）：" + strings.Join(parts, "；") + "。" +
		"除此之外不得改变材料使用与既有禁用规则。"
}
