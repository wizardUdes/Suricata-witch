package main

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
	"gopkg.in/yaml.v2"
)

// 规则更新请求结构体
type RuleUpdateRequest struct {
	Content string `json:"content"` // 规则文件内容
	FileName string `json:"file_name"` // 可选，规则文件名
}

// 处理规则文件更新请求
func handleRuleFileUpdate(w http.ResponseWriter, r *http.Request) {
	// 只允许POST方法
	if r.Method != http.MethodPost {
		jsonResponse(w, Response{
			Code:    405,
			Message: "方法不允许",
		}, http.StatusMethodNotAllowed)
		return
	}

	// 解析请求体
	var requestData RuleUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		jsonResponse(w, Response{
			Code:    400,
			Message: "无效的请求数据",
		}, http.StatusBadRequest)
		return
	}

	// 验证规则内容
	if requestData.Content == "" {
		jsonResponse(w, Response{
			Code:    400,
			Message: "规则内容不能为空",
		}, http.StatusBadRequest)
		return
	}

	// 获取规则目录路径
	ruleDir := "/etc/suricata/rules"
	
	// 如果在Windows环境下测试，可以使用相对路径
	if runtime.GOOS == "windows" {
		// 尝试从配置文件中获取规则目录
		if yamlData, err := ioutil.ReadFile(nodeInfo.ConfigPath); err == nil {
			var config map[string]interface{}
			if err := yaml.Unmarshal(yamlData, &config); err == nil {
				if ruleFiles, ok := config["rule-files"]; ok {
					if ruleFilesArray, ok := ruleFiles.([]interface{}); ok && len(ruleFilesArray) > 0 {
						// 获取第一个规则文件的路径
						if ruleFile, ok := ruleFilesArray[0].(string); ok {
							ruleDir = filepath.Dir(filepath.Join(filepath.Dir(nodeInfo.ConfigPath), ruleFile))
						}
					}
				}
			}
		}
	}

	// 检查规则目录是否存在
	if _, err := os.Stat(ruleDir); os.IsNotExist(err) {
		logger.Printf("规则目录不存在: %s", ruleDir)
		jsonResponse(w, Response{
			Code:    500,
			Message: "规则目录不存在",
		}, http.StatusInternalServerError)
		return
	}

	// 确定规则文件名
	fileName := "custom.rules"
	if requestData.FileName != "" {
		// 确保文件名安全且有.rules后缀
		fileName = filepath.Base(requestData.FileName)
		if filepath.Ext(fileName) != ".rules" {
			fileName += ".rules"
		}
	}

	// 构建规则文件路径
	ruleFilePath := filepath.Join(ruleDir, fileName)

	// 备份原规则文件（如果存在）
	if _, err := os.Stat(ruleFilePath); err == nil {
		backupPath := ruleFilePath + ".bak." + time.Now().Format("20060102150405")
		originalContent, err := ioutil.ReadFile(ruleFilePath)
		if err == nil {
			err = ioutil.WriteFile(backupPath, originalContent, 0644)
			if err != nil {
				logger.Printf("备份规则文件失败: %v", err)
				// 继续执行，不中断流程
			}
		}
	}

	// 写入新规则内容
	err := ioutil.WriteFile(ruleFilePath, []byte(requestData.Content), 0644)
	if err != nil {
		logger.Printf("写入规则文件失败: %v", err)
		jsonResponse(w, Response{
			Code:    500,
			Message: "写入规则文件失败",
		}, http.StatusInternalServerError)
		return
	}

	// 尝试重新加载规则
	go reloadSuricataRules()

	// 返回成功响应
	jsonResponse(w, Response{
		Code:    200,
		Message: "规则文件更新成功",
		Data: map[string]string{
			"file_path": ruleFilePath,
		},
	}, http.StatusOK)
}