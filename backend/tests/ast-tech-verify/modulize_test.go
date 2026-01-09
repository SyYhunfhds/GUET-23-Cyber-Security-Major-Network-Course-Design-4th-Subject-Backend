package ast_tech_verify

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/creasty/defaults"
	"github.com/spf13/viper"
)

// 给Agent Tool扫描工具用
type FuncName struct {
	// 默认无前缀
	Prefix string `yaml:"prefix" mapstructure:"prefix" default:""`
	// 默认后缀为4LLM
	Postfix string `yaml:"postfix" mapstructure:"postfix" default:"4LLM"`
	// 默认不包含需要的子字符串
	Suffix string `yaml:"suffix" mapstructure:"suffix" default:""`
}
type ActionDefinition struct {
	FuncName `yaml:"func_name" mapstructure:"func_name"`
	// 默认需要函数注释
	NeedFuncDoc     bool     `yaml:"need_doc" mapstructure:"need_doc" default:"true"`
	FuncParams      []string `yaml:"func_params" mapstructure:"func_params"`
	FuncReturnTypes []string `yaml:"func_return_types" mapstructure:"func_return_types"`
}
type Config struct {
	FixedRequirements    ActionDefinition `yaml:"fixed" mapstructure:"fixed"`
	ExpandedRequirements ActionDefinition `yaml:"expanded" mapstructure:"expanded"`
}

func (def *ActionDefinition) PostInitIfFixed() {
	if def.FuncParams == nil {
		def.FuncParams = []string{"context.Context", "monitorV2.MonitorV2", "[]any"}
	}
	if def.FuncReturnTypes == nil {
		def.FuncReturnTypes = []string{"any", "error"}
	}
}

func (def *ActionDefinition) PostInitIfExpanded() {
	if def.FuncParams == nil {
		def.FuncParams = []string{"context.Context", "monitorV2.MonitorV2", "[]any", "string", "[]string"}
	}
	if def.FuncReturnTypes == nil {
		def.FuncReturnTypes = []string{"any", "error"}
	}
}

func TestStringPrefix(t *testing.T) {
	prefix := ""
	fruits := []string{"apple", "banana", "cherry"}
	for _, fruit := range fruits {
		if strings.HasPrefix(fruit, prefix) {
			log.Println(fruit)
		}
	}
}

func TestLoadConfig(t *testing.T) {
	viper.AddConfigPath(".")
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	var conf Config
	if err := viper.ReadInConfig(); err != nil {
		t.Errorf("无法读取配置文件: %v", err)
		return
	}
	if err := defaults.Set(&conf); err != nil {
		t.Errorf("无法设置config默认值: %v", err)
		return
	}
	log.Printf("配置文件默认值加载成功: %+v", conf)

	if err := viper.Unmarshal(&conf); err != nil {
		t.Errorf("无法将配置文件内容解析为结构体: %v", err)
		return
	}
	log.Printf("配置文件内容解析成功: %+v", conf)

	conf.FixedRequirements.PostInitIfFixed()
	conf.ExpandedRequirements.PostInitIfExpanded()
	log.Printf("配置文件内容处理成功: %+v", conf)
}

var conf *Config

func getConfig() *Config {
	if conf != nil {
		return conf
	}

	viper.AddConfigPath(".")
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	var config Config
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("无法读取配置文件: %v", err)
	}
	if err := defaults.Set(&config); err != nil {
		log.Printf("无法设置config默认值: %v", err)
	}
	if err := viper.Unmarshal(&conf); err != nil {
		log.Printf("无法将配置文件内容解析为结构体: %v", err)
	}

	config.FixedRequirements.PostInitIfFixed()
	config.ExpandedRequirements.PostInitIfExpanded()
	conf = &config

	return &config
}

func TestLoadConfigV2(t *testing.T) {
	viper.AddConfigPath(".")
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	var conf Config
	if err := viper.ReadInConfig(); err != nil {
		t.Errorf("无法读取配置文件: %v", err)
		return
	}
	/*
		if err := defaults.Set(&conf); err != nil {
				t.Errorf("无法设置config默认值: %v", err)
				return
			}
			log.Printf("配置文件默认值加载成功: %+v", conf)
	*/

	if err := viper.Unmarshal(&conf); err != nil {
		t.Errorf("无法将配置文件内容解析为结构体: %v", err)
		return
	}
	log.Printf("配置文件内容解析成功: %+v", conf)

	conf.FixedRequirements.PostInitIfFixed()
	conf.ExpandedRequirements.PostInitIfExpanded()
	log.Printf("配置文件内容处理成功: %+v", conf)
}

// 便于结构化导出JSON配置对象
type StructuredFixedAction struct {
	Type        string         `json:"type" default:"function"`
	Name        string         `json:"name"`        // Name 即函数对应的短功能描述
	Description string         `json:"description"` // Description 即函数对应的注释文档
	Parameters  map[string]any `json:"parameters"`  // Parameters 即函数参数, 使用预设模板
}

func (def *StructuredFixedAction) outputPath() string {
	return "fixed_action_agent_tool.json"
}
func (def *StructuredFixedAction) PostInit() {
	_ = defaults.Set(def)
	def.Parameters = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"agent_id": map[string]any{
				"type": "integer",
			},
		},
	}
}

// Save 保存扫描配置到本地, 并且不管能不能成这函数都不会吱声
func (def *StructuredFixedAction) Save() {
	bytes, _ := json.Marshal(def)
	_ = os.WriteFile(def.outputPath(), bytes, 0644)
}

func loadSourceCode() string {
	fileName := "./src.txt"
	content, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatalf("无法读取文件: %v", err)
		return ""
	}
	return string(content)
}
func loadCodeFromFile(fileName string) string {
	content, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatalf("无法读取文件: %v", err)
		return ""
	}
	return string(content)
}

func findToolFuncV5(f *ast.File) map[string]string {
	targetFuncNamePostfix := "4LLM"
	targetParamTypes := []string{"context.Context", "monitorV2.MonitorV2", "[]any"}
	targetRetTypes := []string{"any", "error"}

	resultFuncNames := make(map[string]string)

	var paramTypes []string
	var retTypes []string

	ast.Inspect(f, func(node ast.Node) bool {
		fn, ok := node.(*ast.FuncDecl) // 断言为函数声明
		if !ok {
			return true
		}

		// 寻找后缀为`4LLM`
		if !strings.HasSuffix(fn.Name.Name, targetFuncNamePostfix) {
			return true
		}

		// 检查参数
		params := fn.Type.Params.List

		if len(params) >= 1 {
			paramTypes = make([]string, len(params))
			for i, param := range params {
				paramTypes[i] = getTypeNameV3(param.Type, nil)
			}
			// log.Printf("函数 %v 的参数类型为: %v", fn.Name.Name, paramTypes)
		}

		// 检查返回值, 期望结构为any和error
		if fn.Type.Results != nil {
			results := fn.Type.Results.List
			if len(results) == 2 {
				retTypes = make([]string, len(results))
				for i, result := range results {
					retTypes[i] = getTypeNameV3(result.Type, nil)
				}
				// log.Printf("函数 %v 的返回值的类型为: %v", fn.Name.Name, retTypes)
			}
		}

		if reflect.DeepEqual(targetRetTypes, retTypes) && reflect.DeepEqual(targetParamTypes, paramTypes) {
			if fn.Doc != nil {
				resultFuncNames[fn.Name.Name] = fn.Doc.Text()
			}
		}
		return true
	})
	// log.Printf("符合结构的函数为: \n%#v", resultFuncNames)

	return resultFuncNames
}

func TestScan(t *testing.T) {
	content := loadSourceCode() // 需要合成同步动作分发器和异步动作分发器两边的代码才能分析

	fset := token.NewFileSet()
	// 第四个参数必须为ParseComments, 确保能够扫描到注释
	f, err := parser.ParseFile(fset, "main.go", content, parser.ParseComments)
	if err != nil {
		t.Errorf("parse file error: %v", err)
		return
	}

	vars := findVar(f)
	funcs := findToolFuncV5(f)
	// log.Printf("搜索到的函数为: %+v", funcs)
	for k, v := range vars {
		lowercaseFirstStr := strings.ToLower(k[1:2])
		targetFuncName := lowercaseFirstStr + k[2:] + "4LLM"

		if _, exists := funcs[targetFuncName]; exists {
			log.Printf("固定动作函数名为: %v, 注释为: %v, 对应的短功能描述为: %v",
				targetFuncName, funcs[targetFuncName], v,
			)
		}
		// log.Printf("还原得到的函数名为: %v", targetFuncName)
	}
}

func TestFindHubDir(t *testing.T) {
	// 先找到根目录
	path := "."
	absPath, _ := filepath.Abs(path)
	absDir := filepath.Dir(absPath)

	maxCycle := 10
	for ; maxCycle > 0; maxCycle-- {
		log.Printf("当前位于: %v", absDir)
		if _, err := os.Stat(filepath.Join(absDir, "main.go")); err == nil {
			log.Printf("找到main.go文件, 根目录为: %v", absDir)
			break
		}

		absDir = filepath.Dir(absDir)
	}

	// 然后直奔目标目录
	targetDir := filepath.Join(absDir, "\\hubs\\v2")
	log.Printf("目标目录为: %v", targetDir)

	files, err := os.ReadDir(targetDir)
	if err != nil {
		log.Fatalf("无法读取目录: %v", err)
	}
	for _, file := range files {
		log.Printf("文件名为: %v", filepath.Join(targetDir, file.Name()))
	}
}

func getHubFiles() []string {
	path := "."
	absPath, _ := filepath.Abs(path)
	absDir := filepath.Dir(absPath)

	maxCycle := 10
	for ; maxCycle > 0; maxCycle-- {
		log.Printf("当前位于: %v", absDir)
		if _, err := os.Stat(filepath.Join(absDir, "main.go")); err == nil {
			log.Printf("找到main.go文件, 根目录为: %v", absDir)
			break
		}

		absDir = filepath.Dir(absDir)
	}

	// 然后直奔目标目录
	targetDir := filepath.Join(absDir, "\\hubs\\v2")
	log.Printf("目标目录为: %v", targetDir)

	files, err := os.ReadDir(targetDir)
	if err != nil {
		log.Fatalf("无法读取目录: %v", err)
	}
	res := make([]string, len(files))
	for i, file := range files {
		res[i] = filepath.Join(targetDir, file.Name())
	}
	return res
}

func TestScanV2(t *testing.T) {
	// content := loadSourceCode() // 需要合成同步动作分发器和异步动作分发器两边的代码才能分析
	fset := token.NewFileSet()

	var vars = map[string]string{}
	var funcs = map[string]string{}
	files := getHubFiles()
	for _, file := range files {
		// content := loadCodeFromFile(file)

		f, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
		if err != nil {
			t.Errorf("parse file error: %v", err)
			return
		}
		tempVars := findVar(f)
		tempFuncs := findToolFuncV5(f)
		// log.Printf("搜索到的函数为: %+v", funcs)

		for k, v := range tempVars {
			vars[k] = v
		}
		for k, v := range tempFuncs {
			funcs[k] = v
		}
	}

	for k, v := range vars {
		lowercaseFirstStr := strings.ToLower(k[1:2])
		targetFuncName := lowercaseFirstStr + k[2:] + "4LLM"

		if _, exists := funcs[targetFuncName]; exists {
			log.Printf("固定动作函数名为: %v, 注释为: %v, 对应的短功能描述为: %v",
				targetFuncName, funcs[targetFuncName], v,
			)
		}
		// log.Printf("还原得到的函数名为: %v", targetFuncName)
	}
}

func TestScanV3(t *testing.T) {
	// content := loadSourceCode() // 需要合成同步动作分发器和异步动作分发器两边的代码才能分析
	fset := token.NewFileSet()

	var vars = map[string]string{}
	var funcs = map[string]string{}
	var structuredFuncs = map[string]StructuredFixedAction{}

	files := getHubFiles()
	for _, file := range files {
		// content := loadCodeFromFile(file)

		f, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
		if err != nil {
			t.Errorf("parse file error: %v", err)
			return
		}
		tempVars := findVar(f)
		tempFuncs := findToolFuncV5(f)
		// log.Printf("搜索到的函数为: %+v", funcs)

		for k, v := range tempVars {
			vars[k] = v
		}
		for k, v := range tempFuncs {
			funcs[k] = v
		}
	}

	for k, v := range vars {
		lowercaseFirstStr := strings.ToLower(k[1:2])
		targetFuncName := lowercaseFirstStr + k[2:] + "4LLM"

		if _, exists := funcs[targetFuncName]; exists {
			log.Printf("固定动作函数名为: %v, 注释为: %v, 对应的短功能描述为: %v",
				targetFuncName, funcs[targetFuncName], v,
			)

			temp := StructuredFixedAction{
				Name:        targetFuncName,
				Description: funcs[targetFuncName],
			}
			temp.PostInit()

			structuredFuncs[targetFuncName] = temp
		}
		// log.Printf("还原得到的函数名为: %v", targetFuncName)
	}
	for k, v := range structuredFuncs {
		log.Printf("结构化固定动作函数名为: %v, 注释为: %v, 对应的短功能描述为: %v",
			k, v.Description, vars[v.Name],
		)
	}
}
