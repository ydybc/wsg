package service

import (
	"WsgSpider/datadrive"
)

//用于更新与生成规则的总集合 可在运行中重置规则
func RuleGenerate(configDir, RuleDir string) {
	RuleSet = datadrive.LoadRules(configDir, RuleDir)
}
