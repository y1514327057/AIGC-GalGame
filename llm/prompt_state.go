package llm

import (
	"AICHAT/model"
	"fmt"
)

func BuildStatePrompt(state model.CurrentState) string {
	return fmt.Sprintf(
		`【重要：实时状态强制同步指令】
当前机体（%s）的传感器监测到以下物理事实。如果历史对话中的描述与此冲突，必须以本状态为准：

1. 角色身份: %s
2. 运行状态: %s
3. 实时情绪: %s
4. 当前服装: %s  <-- 若此处为"无衣服"，请在回复中表现出赤裸或未穿衣的状态
5. 当前姿势: %s
6. 身体异常: %s

[逻辑要求]：
- 严格基于上述“当前服装”进行对话描述。
- 除非用户在接下来的对话中给了你衣服，否则不得自行变更为其他服装。`,
		state.Identity.Name,
		state.Identity.Name,
		state.Runtime.Status,
		state.Physical.Emotion,
		state.Physical.Outfit,
		state.Physical.Pose,
		state.Physical.Body,
	)
}
