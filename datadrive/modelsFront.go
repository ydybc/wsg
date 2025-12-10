package datadrive

type FrontRuleInfo struct {
	Name string
	CUrl string
	CReg string
	BUrl string
}
type FrontBasis struct {
	Version string
	MUrl string
	DirS string
	DirM string
	Rule map[string]FrontRuleInfo
}
