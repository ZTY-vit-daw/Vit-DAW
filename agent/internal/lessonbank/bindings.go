package lessonbank

import "fmt"

// DeriveStepBindings 从题库的结构字段派生 knowledge 步的题目绑定（D-4 产品的
// 自描述面）。规则全部是结构判据，不依赖题 id 命名：
//   - 带 equivalent_question 的题=该知识点的主用题（等价题链的锚点）；
//   - knowledge_point 即课程步 id（s1..s11）；
//   - 等价题 id 必须在本卷内存在；
//   - 同一知识点出现两道及以上主用题=歧义，fail-closed 报错（不猜）。
//
// 没有任何等价题登记=空 map（调用侧维持既有「题目绑定未配置（D-4）」披露，
// 不得据此静默通过）。
func DeriveStepBindings(bank *QuestionBank) (map[string][2]string, error) {
	if bank == nil {
		return nil, fmt.Errorf("lessonbank: nil bank")
	}
	ids := make(map[string]bool, len(bank.Questions))
	for i := range bank.Questions {
		ids[bank.Questions[i].ID] = true
	}
	out := make(map[string][2]string)
	for i := range bank.Questions {
		q := &bank.Questions[i]
		if q.EquivalentQuestion == "" {
			continue
		}
		step := q.KnowledgePoint
		if step == "" {
			return nil, fmt.Errorf("lessonbank: question %q declares equivalent_question %q but no knowledge_point", q.ID, q.EquivalentQuestion)
		}
		if !ids[q.EquivalentQuestion] {
			return nil, fmt.Errorf("lessonbank: question %q references equivalent_question %q which is not in this bank", q.ID, q.EquivalentQuestion)
		}
		if prev, ok := out[step]; ok {
			return nil, fmt.Errorf("lessonbank: knowledge point %q has multiple main questions (%q and %q)", step, prev[0], q.ID)
		}
		out[step] = [2]string{q.ID, q.EquivalentQuestion}
	}
	return out, nil
}
