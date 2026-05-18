package retriever

import (
	"context"
	"math"
	"sort"
)

type Document struct {
	ID      string
	Content string
	Vector  []float64
}

type Retriever struct {
	documents []Document
}

func New() *Retriever {
	return &Retriever{
		documents: knowledgeBase(),
	}
}

func (r *Retriever) Query(ctx context.Context, question string, topK int) ([]string, error) {
	queryVec := mockEmbed(question)

	var scored []struct {
		doc   Document
		score float64
	}
	for _, doc := range r.documents {
		sim := cosineSimilarity(queryVec, doc.Vector)
		scored = append(scored, struct {
			doc   Document
			score float64
		}{doc, sim})
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	if topK > len(scored) {
		topK = len(scored)
	}

	results := make([]string, 0, topK)
	for i := 0; i < topK; i++ {
		results = append(results, scored[i].doc.Content)
	}
	return results, nil
}

func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

// mockEmbed generates a deterministic mock embedding vector based on word presence.
// Dimension: 8. Simple bag-of-words approach: each known word maps to a dimension index.
func mockEmbed(text string) []float64 {
	vec := make([]float64, 8)
	keywords := map[string]int{
		"年假": 0, "请假": 0, "休假": 0,
		"薪资": 1, "工资": 1, "薪酬": 1,
		"入职": 2, "招聘": 2, "面试": 2,
		"社保": 3, "公积金": 3,
		"报销": 4, "发票": 4,
		"加班": 5, "调休": 5,
		"培训": 6, "学习": 6, "发展": 6,
		"绩效": 7, "考核": 7, "评估": 7,
	}
	for word, idx := range keywords {
		if contains(text, word) {
			vec[idx] = 1.0
		}
	}
	return vec
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	runes := []rune(s)
	sub := []rune(substr)
	for i := 0; i <= len(runes)-len(sub); i++ {
		match := true
		for j := range sub {
			if runes[i+j] != sub[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// knowledgeBase returns pre-defined enterprise documents with mock vectors.
func knowledgeBase() []Document {
	return []Document{
		{
			ID:      "1",
			Content: "公司年假政策：员工入职满一年后可享受每年5天带薪年假。满十年可享受10天，满二十年可享受15天。年假需提前3个工作日通过HR系统申请。",
			Vector:  []float64{1, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			ID:      "2",
			Content: "薪资发放规定：每月15日发放上月工资。如遇节假日则提前至最近工作日。工资单可通过企业微信查看。",
			Vector:  []float64{0, 1, 0, 0, 0, 0, 0, 0},
		},
		{
			ID:      "3",
			Content: "入职流程：新员工入职当天需携带身份证、学历证明原件到HR部门报到。入职当天签订劳动合同，领取办公设备。新员工试用期为3-6个月。",
			Vector:  []float64{0, 0, 1, 0, 0, 0, 0, 0},
		},
		{
			ID:      "4",
			Content: "社保与公积金：公司为全体员工缴纳五险一金。缴费基数为员工上年度月平均工资。住房公积金缴存比例为个人和公司各12%。",
			Vector:  []float64{0, 0, 0, 1, 0, 0, 0, 0},
		},
		{
			ID:      "5",
			Content: "费用报销流程：报销需在发生日起30天内提交。5000元以下由部门经理审批，5000元以上需总经理审批。发票需为增值税专用发票。",
			Vector:  []float64{0, 0, 0, 0, 1, 0, 0, 0},
		},
		{
			ID:      "6",
			Content: "加班管理规定：工作日加班按1.5倍工资计算，休息日加班按2倍计算，法定节假日加班按3倍计算。加班需提前申请并经主管批准。",
			Vector:  []float64{0, 0, 0, 0, 0, 1, 0, 0},
		},
		{
			ID:      "7",
			Content: "培训发展计划：公司每年为员工提供不少于40小时的培训。包括入职培训、岗位技能培训和管理能力培训。员工可申请外部培训费用报销。",
			Vector:  []float64{0, 0, 0, 0, 0, 0, 1, 0},
		},
		{
			ID:      "8",
			Content: "绩效考核制度：绩效考核每季度进行一次。考核结果分为S/A/B/C四个等级。连续两次C级将进入绩效改进计划。年度优秀员工可获得额外奖金。",
			Vector:  []float64{0, 0, 0, 0, 0, 0, 0, 1},
		},
	}
}
