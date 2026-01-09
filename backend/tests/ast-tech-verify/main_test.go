package ast_tech_verify

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// 第一部分: 搜索函数
// 1.1: 搜索函数名称和注释
func TestLevel1_1(t *testing.T) {
	src := `
package main
// GetWeather 能够获取指定城市的实时天气
func GetWeather(city string) (string, error) {
    return "sunny", nil
}
`
	fset := token.NewFileSet()
	// 第四个参数必须为ParseComments, 确保能够扫描到注释
	f, err := parser.ParseFile(fset, "main.go", src, parser.ParseComments)
	if err != nil {
		t.Errorf("parse file error: %v", err)
		return
	}

	// 遍历查找函数声明
	ast.Inspect(f, func(node ast.Node) bool {
		fn, ok := node.(*ast.FuncDecl) // 尝试断言为函数声明
		if ok {
			log.Printf("function name: %s", fn.Name.Name)

			// 检查注释是否存在
			if fn.Doc != nil {
				log.Printf("function doc: %s", fn.Doc.Text())
			} else {
				t.Errorf("function %v doc not found", fn.Name.Name)
				os.Exit(1)
			}
		}

		return true
	})
}

// 1.2: 搜索函数的名称、参数和返回值
func findToolFuncV1(f *ast.File) {
	ast.Inspect(f, func(node ast.Node) bool {
		fn, ok := node.(*ast.FuncDecl) // 断言为函数声明
		if !ok {
			return true
		}

		// 寻找后缀为`4LLM`
		if !strings.HasSuffix(fn.Name.Name, "4LLM") {
			return true
		}

		// 检查参数
		params := fn.Type.Params.List
		if len(params) >= 1 {
			firstParamType := getTypeNameV2(params[0].Type, nil)
			log.Printf("函数 %v 的第一个参数为: %v\n",
				fn.Name.Name,
				firstParamType,
			)
		}

		// 检查返回值, 期望结构为any和error
		if fn.Type.Results != nil {
			results := fn.Type.Results.List
			if len(results) == 2 {
				retType := getTypeNameV2(results[1].Type, nil)
				if retType == "error" {
					log.Printf("函数 %v 的第二个返回值的类型为: %v", fn.Name.Name, retType)
				}
			}
		}

		return true
	})
}
func TestLevel1_2(t *testing.T) {
	src := `
package main

import (
	monitorV2 "backend/entity/monitor/v2"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"runtime/debug"
	"sync"
	"time"

	"github.com/tmc/langchaingo/llms"
)


func simpleInventoryDetect4LLM(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	name, _ := m.GetSysName()
	descr, _ := m.GetSysDescr()
	location, _ := m.GetSysLocation()
	contact, _ := m.GetSysContact()

	return map[string]any{
		KSysName4LLM:     name,
		KSysDescr4LLM:    descr,
		KSysLocation4LLM: location,
		KSysContact4LLM:  contact,
		KOSType4LLM:      m.GetOSType(),
	}, nil
}

func sysUpTimeFormat(uptime uint32) string {
	realSeconds := uptime / 100

	days := realSeconds / 86400
	hours := (realSeconds % 86400) / 3600
	minutes := (realSeconds % 3600) / 60
	seconds := realSeconds % 60
	return fmt.Sprintf("%v天%v小时%v分%v秒", days, hours, minutes, seconds)
}

func coreHealthCheck4LLM(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	cpu, err := m.GetCPUStat()
	if err != nil {
		return nil, err
	}
	mem, err := m.GetMemoryStat()
	if err != nil {
		return nil, err
	}
	uptime, err := m.GetSysUpTime()

	var uptimeTuned any
	if err == nil {
		uptimeTuned = sysUpTimeFormat(uptime)
	} else {
		uptimeTuned = "无法获取系统已运行时间, 可能原因是网络波动"
	}

	return map[string]any{
		KCPUStat4LLM:   cpu,
		KMemStat4LLM:   mem,
		KSysUptime4LLM: uptimeTuned,
	}, nil
}

`
	fset := token.NewFileSet()
	// 第四个参数必须为ParseComments, 确保能够扫描到注释
	f, err := parser.ParseFile(fset, "main.go", src, parser.ParseComments)
	if err != nil {
		t.Errorf("parse file error: %v", err)
		return
	}

	// 遍历查找函数声明
	findToolFuncV1(f)
}

// 1.3: 进一步确定函数的返回值结构

func findToolFuncV2(f *ast.File) {
	targetFuncNamePostfix := "4LLM"
	targetParamTypes := []string{"context.Context", "monitorV2.MonitorV2", "[]any"}
	targetRetTypes := []string{"any", "error"}

	resultFuncNames := make([]string, 0)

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
			log.Printf("函数 %v 的参数类型为: %v", fn.Name.Name, paramTypes)
		}

		// 检查返回值, 期望结构为any和error
		if fn.Type.Results != nil {
			results := fn.Type.Results.List
			if len(results) == 2 {
				retTypes = make([]string, len(results))
				for i, result := range results {
					retTypes[i] = getTypeNameV3(result.Type, nil)
				}
				log.Printf("函数 %v 的返回值的类型为: %v", fn.Name.Name, retTypes)
			}
		}

		if reflect.DeepEqual(targetRetTypes, retTypes) && reflect.DeepEqual(targetParamTypes, paramTypes) {
			resultFuncNames = append(resultFuncNames, fn.Name.Name)
		}
		return true
	})
	log.Printf("符合结构的函数为: \n%#v", resultFuncNames)
}

func TestLevel1_3(t *testing.T) {
	src := `
package main

import (
	monitorV2 "backend/entity/monitor/v2"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"runtime/debug"
	"sync"
	"time"

	"github.com/tmc/langchaingo/llms"
)


func sysUpTimeFormat(uptime uint32) string {
	realSeconds := uptime / 100

	days := realSeconds / 86400
	hours := (realSeconds % 86400) / 3600
	minutes := (realSeconds % 3600) / 60
	seconds := realSeconds % 60
	return fmt.Sprintf("%v天%v小时%v分%v秒", days, hours, minutes, seconds)
}

// coreHealthCheck4LLM 执行核心健康检查，获取CPU、内存和系统已运行时间
func coreHealthCheck4LLM(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	cpu, err := m.GetCPUStat()
	if err != nil {
		return nil, err
	}
	mem, err := m.GetMemoryStat()
	if err != nil {
		return nil, err
	}
	uptime, err := m.GetSysUpTime()

	var uptimeTuned any
	if err == nil {
		uptimeTuned = sysUpTimeFormat(uptime)
	} else {
		uptimeTuned = "无法获取系统已运行时间, 可能原因是网络波动"
	}

	return map[string]any{
		KCPUStat4LLM:   cpu,
		KMemStat4LLM:   mem,
		KSysUptime4LLM: uptimeTuned,
	}, nil
}
// fullSystemSnapshot4LLM 执行系统完整快照，获取系统指标和已运行时间
func fullSystemSnapshot4LLM(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	metrics, err := m.GetSystemMetrics()
	if err != nil {
		return nil, err
	}
	uptime, err := m.GetSysUpTime()

	var uptimeTuned any
	if err == nil {
		uptimeTuned = sysUpTimeFormat(uptime)
	} else {
		uptimeTuned = "无法获取系统已运行时间, 可能原因是网络波动"
	}

	return map[string]any{
		KSysMetric4LLM: metrics,
		KSysUptime4LLM: uptimeTuned,
		KTarget4LLM:    m.GetTarget(), // 添加目标设备信息
	}, nil
}


`
	fset := token.NewFileSet()
	// 第四个参数必须为ParseComments, 确保能够扫描到注释
	f, err := parser.ParseFile(fset, "main.go", src, parser.ParseComments)
	if err != nil {
		t.Errorf("parse file error: %v", err)
		return
	}

	// 遍历查找函数声明
	findToolFuncV2(f)
}

// 1.4: 搜索并记录函数注释

func findToolFuncV3(f *ast.File) {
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
			log.Printf("函数 %v 的参数类型为: %v", fn.Name.Name, paramTypes)
		}

		// 检查返回值, 期望结构为any和error
		if fn.Type.Results != nil {
			results := fn.Type.Results.List
			if len(results) == 2 {
				retTypes = make([]string, len(results))
				for i, result := range results {
					retTypes[i] = getTypeNameV3(result.Type, nil)
				}
				log.Printf("函数 %v 的返回值的类型为: %v", fn.Name.Name, retTypes)
			}
		}

		if reflect.DeepEqual(targetRetTypes, retTypes) && reflect.DeepEqual(targetParamTypes, paramTypes) {
			if fn.Doc != nil {
				resultFuncNames[fn.Name.Name] = fn.Doc.Text()
			}
		}
		return true
	})
	log.Printf("符合结构的函数为: \n%#v", resultFuncNames)
}

func TestLevel1_4(t *testing.T) {
	src := `
package main

import (
	monitorV2 "backend/entity/monitor/v2"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"runtime/debug"
	"sync"
	"time"

	"github.com/tmc/langchaingo/llms"
)


func sysUpTimeFormat(uptime uint32) string {
	realSeconds := uptime / 100

	days := realSeconds / 86400
	hours := (realSeconds % 86400) / 3600
	minutes := (realSeconds % 3600) / 60
	seconds := realSeconds % 60
	return fmt.Sprintf("%v天%v小时%v分%v秒", days, hours, minutes, seconds)
}

// coreHealthCheck4LLM 执行核心健康检查，获取CPU、内存和系统已运行时间
func coreHealthCheck4LLM(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	cpu, err := m.GetCPUStat()
	if err != nil {
		return nil, err
	}
	mem, err := m.GetMemoryStat()
	if err != nil {
		return nil, err
	}
	uptime, err := m.GetSysUpTime()

	var uptimeTuned any
	if err == nil {
		uptimeTuned = sysUpTimeFormat(uptime)
	} else {
		uptimeTuned = "无法获取系统已运行时间, 可能原因是网络波动"
	}

	return map[string]any{
		KCPUStat4LLM:   cpu,
		KMemStat4LLM:   mem,
		KSysUptime4LLM: uptimeTuned,
	}, nil
}
// fullSystemSnapshot4LLM 执行系统完整快照，获取系统指标和已运行时间
func fullSystemSnapshot4LLM(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	metrics, err := m.GetSystemMetrics()
	if err != nil {
		return nil, err
	}
	uptime, err := m.GetSysUpTime()

	var uptimeTuned any
	if err == nil {
		uptimeTuned = sysUpTimeFormat(uptime)
	} else {
		uptimeTuned = "无法获取系统已运行时间, 可能原因是网络波动"
	}

	return map[string]any{
		KSysMetric4LLM: metrics,
		KSysUptime4LLM: uptimeTuned,
		KTarget4LLM:    m.GetTarget(), // 添加目标设备信息
	}, nil
}


`
	fset := token.NewFileSet()
	// 第四个参数必须为ParseComments, 确保能够扫描到注释
	f, err := parser.ParseFile(fset, "main.go", src, parser.ParseComments)
	if err != nil {
		t.Errorf("parse file error: %v", err)
		return
	}

	// 遍历查找函数声明
	findToolFuncV3(f)
}

// 第二部分: 搜索变量

// 2.1: 搜索变量声明和变量的值
func TestLevel2_1(t *testing.T) {
	src := `
package main
var (
	KSimpleInventoryDetect     = "基础资产发现"
	KCoreHealthCheck           = "核心健康自检"
	KFullSystemSnapshot        = "全量系统快照"
	KStorageAndNetworkOverview = "存储与网络概览"
	KHeartbeat                 = "心跳/连接活性检测"
	KRemoteReboot              = "远程重启"
)

// 返回值键名 (以K大写字母开头)
var (
	KSysName     = "sys_name"
	KSysDescr    = "sys_descr"
	KSysLocation = "sys_location"
	KSysContact  = "sys_contact"

	KOSType = "os_type"
	KTarget = "target"

	KCPUStat   = "cpu_stat"
	KMemStat   = "mem_stat"
	KSysUptime = "sys_uptime"

	KDiskStats  = "disk_stats"
	KNetIfStats = "net_if_stats"
	KSysMetric  = "sys_metric"
)
`
	fset := token.NewFileSet()
	// 第四个参数必须为ParseComments, 确保能够扫描到注释
	f, err := parser.ParseFile(fset, "main.go", src, parser.ParseComments)
	if err != nil {
		t.Errorf("parse file error: %v", err)
		return
	}

	// 查找声明块
	ast.Inspect(f, func(node ast.Node) bool {
		decl, ok := node.(*ast.GenDecl)
		if !ok || decl.Tok != token.VAR { // 只要var声明
			// t.Errorf("不要var变量")
			return true
		}
		// log.Printf("decl: %#v", decl)

		// 遍历变量定义
		for _, specification := range decl.Specs {
			vSpec, ok := specification.(*ast.ValueSpec) // 断言为变量声明
			if !ok {
				continue // 不是就找下一个
			}

			// 检查变量名和类型
			for i, name := range vSpec.Names {
				log.Printf("variable name: %s, type: %v", name.Name, vSpec.Type)

				// 如果是固定结构的变量 (以大写字母K为开头)
				if strings.HasPrefix(name.Name, "K") {
					// 提取它的初始值
					if len(vSpec.Values) > i {
						val := vSpec.Values[i].(*ast.BasicLit).Value
						log.Printf("variable value: %s", val)
					}
				}
			}
		}
		return true
	})
}

// 2.2: 确认变量的类型

// 需要一个辅助函数
func getTypeNameV2(expr ast.Expr, value ast.Expr) string {
	if expr != nil {
		switch t := expr.(type) {
		case *ast.Ident:
			return t.Name // 普通类型, 直接返回名称; 包括string、int、myStruct
		case *ast.SelectorExpr:
			// 带包名的类型, 如context.Context
			// <package>.Var
			return fmt.Sprintf("%s.%s", t.X.(*ast.Ident).Name, t.Sel.Name)
		case *ast.StarExpr:
			// 指针类型, 如*string
			return "*" + getTypeNameV2(t.X, nil)
		case *ast.ArrayType:
			// 数组类型, 如[]string
			return "[]" + getTypeNameV2(t.Elt, nil)
		default:
			return "unknown"
		}
	} else if value != nil { // 如果类型找不到就得找值
		switch v := value.(type) {
		case *ast.BasicLit:
			// 根据字面量类型推断
			switch v.Kind {
			case token.STRING:
				return "string"
			case token.INT:
				return "int"
			case token.FLOAT:
				return "float64"
			case token.CHAR:
				return "char"
			case token.IMAG:
				return "imag"
			default:
				return "unknown"
			}
		case *ast.Ident:
			// 可能是引用了另一个变量, 也可能就是true/false这些内置字面量
			if v.Name == "true" || v.Name == "false" {
				return "bool"
			}
		}
	}
	return "inferred/unknown"
}

// 兼容any和interface{}类型
func getTypeNameV3(expr ast.Expr, value ast.Expr) string {
	if expr != nil {
		switch t := expr.(type) {
		case *ast.Ident:
			return t.Name // 普通类型, 直接返回名称; 包括string、int、myStruct
		case *ast.SelectorExpr:
			// 带包名的类型, 如context.Context
			// <package>.Var
			return fmt.Sprintf("%s.%s", t.X.(*ast.Ident).Name, t.Sel.Name)
		case *ast.StarExpr:
			// 指针类型, 如*string
			return "*" + getTypeNameV2(t.X, nil)
		case *ast.ArrayType:
			// 数组类型, 如[]string
			return "[]" + getTypeNameV2(t.Elt, nil)
		case *ast.InterfaceType:
			if t.Methods == nil || len(t.Methods.List) == 0 {
				return "any"
			}
			return "interface{...}"
		default:
			return "unknown"
		}
	} else if value != nil { // 如果类型找不到就得找值
		switch v := value.(type) {
		case *ast.BasicLit:
			// 根据字面量类型推断
			switch v.Kind {
			case token.STRING:
				return "string"
			case token.INT:
				return "int"
			case token.FLOAT:
				return "float64"
			case token.CHAR:
				return "char"
			case token.IMAG:
				return "imag"
			default:
				return "unknown"
			}
		case *ast.Ident:
			// 可能是引用了另一个变量, 也可能就是true/false这些内置字面量
			if v.Name == "true" || v.Name == "false" {
				return "bool"
			}
		}
	}
	return "inferred/unknown"
}
func TestLevel2_2(t *testing.T) {
	// 不加类型的var是编译时才能推断出类型的
	// 而ast是静态分析, 自然看不出类型
	src := `
package main
var (
	KSimpleInventoryDetect     = "基础资产发现"
	KCoreHealthCheck           = "核心健康自检"
	KFullSystemSnapshot        = "全量系统快照"
	KStorageAndNetworkOverview = "存储与网络概览"
	KHeartbeat                 = "心跳/连接活性检测"
	KRemoteReboot              = "远程重启"
)

// 返回值键名 (以K大写字母开头)
var (
	KSysName     = "sys_name"
	KSysDescr    = "sys_descr"
	KSysLocation = "sys_location"
	KSysContact  = "sys_contact"

	KOSType = "os_type"
	KTarget = "target"

	KCPUStat   = "cpu_stat"
	KMemStat   = "mem_stat"
	KSysUptime = "sys_uptime"

	KDiskStats  = "disk_stats"
	KNetIfStats = "net_if_stats"
	KSysMetric  = "sys_metric"
)
`
	fset := token.NewFileSet()
	// 第四个参数必须为ParseComments, 确保能够扫描到注释
	f, err := parser.ParseFile(fset, "main.go", src, parser.ParseComments)
	if err != nil {
		t.Errorf("parse file error: %v", err)
		return
	}

	// 查找声明块
	ast.Inspect(f, func(node ast.Node) bool {
		decl, ok := node.(*ast.GenDecl)
		if !ok || decl.Tok != token.VAR { // 只要var声明
			// t.Errorf("不要var变量")
			return true
		}
		// log.Printf("decl: %#v", decl)

		// 遍历变量定义
		for _, specification := range decl.Specs {
			vSpec, ok := specification.(*ast.ValueSpec) // 断言为变量声明
			if !ok {
				continue // 不是就找下一个
			}

			// 检查变量名和类型
			for i, name := range vSpec.Names {
				// 获取当前变量的值节点
				var valNode ast.Expr
				if len(vSpec.Values) > i {
					valNode = vSpec.Values[i]
				}

				log.Printf("variable name: %s, type: %v", name.Name,
					getTypeNameV2(vSpec.Type, valNode))

				// 如果是固定结构的变量 (以大写字母K为开头)
				if strings.HasPrefix(name.Name, "K") {
					// 提取它的初始值
					if len(vSpec.Values) > i {
						val := vSpec.Values[i].(*ast.BasicLit).Value
						unquotedVal, _ := strconv.Unquote(val) // 移除字符串两边的引号
						log.Printf("variable value: %s", unquotedVal)
					}
				}
			}
		}
		return true
	})
}

// 第三部分: 整合变量名与函数信息

func findVar(f *ast.File) map[string]string {

	var resultVars = make(map[string]string)

	ast.Inspect(f, func(node ast.Node) bool {
		decl, ok := node.(*ast.GenDecl)
		if !ok || decl.Tok != token.VAR { // 只要var声明
			// t.Errorf("不要var变量")
			return true
		}
		// log.Printf("decl: %#v", decl)

		// 遍历变量定义
		for _, specification := range decl.Specs {
			vSpec, ok := specification.(*ast.ValueSpec) // 断言为变量声明
			if !ok {
				continue // 不是就找下一个
			}

			// 检查变量名和类型
			for i, name := range vSpec.Names {
				// 获取当前变量的值节点
				// var valNode ast.Expr
				/*
					if len(vSpec.Values) > i {
							valNode = vSpec.Values[i]
						}
				*/

				/*
					log.Printf("variable name: %s, type: %v", name.Name,
							getTypeNameV2(vSpec.Type, valNode))
				*/

				// 如果是固定结构的变量 (以大写字母K为开头)
				if strings.HasPrefix(name.Name, "K") {
					// 提取它的初始值
					if len(vSpec.Values) > i {
						val := vSpec.Values[i].(*ast.BasicLit).Value
						unquotedVal, _ := strconv.Unquote(val) // 移除字符串两边的引号
						// log.Printf("variable value: %s", unquotedVal)

						resultVars[name.Name] = unquotedVal
					}
				}
			}
		}
		return true
	})
	// log.Printf("找到变量: \n%#v", resultVars)
	return resultVars
}

func findToolFuncV4(f *ast.File) map[string]string {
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

func TestLevel3_1(t *testing.T) {
	src := `
package main
var (
	KSimpleInventoryDetect     = "基础资产发现"
	KCoreHealthCheck           = "核心健康自检"
	KFullSystemSnapshot        = "全量系统快照"
	KStorageAndNetworkOverview = "存储与网络概览"
	KHeartbeat                 = "心跳/连接活性检测"
	KRemoteReboot              = "远程重启"
)

// 返回值键名 (以K大写字母开头)
var (
	KSysName     = "sys_name"
	KSysDescr    = "sys_descr"
	KSysLocation = "sys_location"
	KSysContact  = "sys_contact"

	KOSType = "os_type"
	KTarget = "target"

	KCPUStat   = "cpu_stat"
	KMemStat   = "mem_stat"
	KSysUptime = "sys_uptime"

	KDiskStats  = "disk_stats"
	KNetIfStats = "net_if_stats"
	KSysMetric  = "sys_metric"
)


// heartbeat4LLM 执行心跳检测，获取目标设备的名称
func heartbeat4LLM(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	if err := m.Connect(); err != nil {
		return "连接已断开", err
	}
	name, err := m.GetSysName()
	if err != nil {
		return "目标不可达", err
	}
	return "远程主机仍存活: " + name, nil
}

// remoteReboot4LLM 执行远程重启，返回错误
func remoteReboot4LLM(ctx context.Context, m monitorV2.MonitorV2, values []any) (result any, err error) {
	return "暂不支持SNMP SET动作", ErrInterfDependencyLack
}

`
	fset := token.NewFileSet()
	// 第四个参数必须为ParseComments, 确保能够扫描到注释
	f, err := parser.ParseFile(fset, "main.go", src, parser.ParseComments)
	if err != nil {
		t.Errorf("parse file error: %v", err)
		return
	}

	vars := findVar(f)
	funcs := findToolFuncV4(f)
	for k, v := range vars {
		lowercaseFirstStr := strings.ToLower(k[1:2])
		targetFuncName := lowercaseFirstStr + k[2:] + "4LLM"

		if _, exists := funcs[targetFuncName]; exists {
			log.Printf("固定动作函数名为: %v, 注释为: %v, 对应的短功能描述为: %v",
				targetFuncName, funcs[targetFuncName], v,
			)
		}
	}
}
