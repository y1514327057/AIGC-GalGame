package llm

import "AICHAT/model"

type SummaryInterface interface {
	GetChatSummary(history []model.MemoryMessage) (string, error)
	GetFinalSummary(smallSummaries []string) (string, error)
}
