package lessonbank

// 只读工具面（505：catalog 注册 lessonbank.load_bank 供 A-3 课程流程卡消费；
// 本轮只声明目录面 + 本实现，不做 HTTP 端点、不做 harness 分发接线）。
//
// 纯函数、零进程、零写盘：给定题库文件与读数语料文件列表，执行加载三验并
// 返回逐题判定摘要（含拒绝原因披露）。

import "fmt"

// LoadBankSummary 加载题库+语料、执行三验，返回可序列化摘要。
// 返回值形态：
//
//	{
//	  bank_id, question_total, ok_count,
//	  questions: [{id, knowledge_point, type, rule, computed_choice,
//	               computed_click_count, technique_ok, ok, reasons[]}],
//	  rejected: <失败时聚合拒绝原因字符串>
//	}
func LoadBankSummary(bankPath string, corpusPaths []string) (map[string]any, error) {
	corpus, err := LoadCorpus(corpusPaths...)
	if err != nil {
		return nil, fmt.Errorf("lessonbank: 语料加载失败: %w", err)
	}
	loaded, loadErr := LoadBankFile(bankPath, corpus)
	summary := map[string]any{}
	if loaded == nil || loaded.Bank == nil {
		return nil, fmt.Errorf("lessonbank: 题库加载失败: %w", loadErr)
	}
	summary["bank_id"] = loaded.Bank.BankID
	summary["question_total"] = len(loaded.Bank.Questions)
	okCount := 0
	rows := make([]map[string]any, 0, len(loaded.Results))
	for _, res := range loaded.Results {
		if res.OK {
			okCount++
		}
		row := map[string]any{
			"id":              res.QuestionID,
			"knowledge_point": res.KnowledgePoint,
			"type":            res.Type,
			"rule":            res.Rule,
			"technique_ok":    res.TechniqueOK,
			"ok":              res.OK,
			"reasons":         res.Reasons,
		}
		if res.ComputedChoice != "" {
			row["computed_choice"] = res.ComputedChoice
		}
		if len(res.ComputedClick) > 0 {
			row["computed_click_count"] = len(res.ComputedClick)
		}
		rows = append(rows, row)
	}
	summary["questions"] = rows
	summary["ok_count"] = okCount
	if loadErr != nil {
		summary["rejected"] = loadErr.Error()
		return summary, loadErr
	}
	return summary, nil
}
