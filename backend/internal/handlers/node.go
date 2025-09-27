package handlers

import (
	"fmt"
	"net/http"
	"time"

	"netwatch/internal/models"
	"netwatch/pkg/logger"
	"netwatch/pkg/response"

	"github.com/gin-gonic/gin"
)

// NodeHandler 节点管理相关处理器
type NodeHandler struct {
	*BaseHandler
}

// NewNodeHandler 创建节点处理器
func NewNodeHandler(base *BaseHandler) *NodeHandler {
	return &NodeHandler{BaseHandler: base}
}

// ListNodes 获取节点列表
func (h *NodeHandler) ListNodes(c *gin.Context) {
	start := time.Now()
	info := h.GetHandlerInfo(c, "node", "list_nodes")

	defer h.RecoverPanic(c, info)

	page, pageSize := h.GetPaginationParams(c)

	ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	nodes, total, err := h.NodeService.List(ctx, page, pageSize)
	if err != nil {
		h.HandleError(c, info, err, "获取节点列表失败", 0)
		return
	}

	duration := time.Since(start)
	result := map[string]interface{}{
		"nodes":     nodes,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}

	h.HandleSuccess(c, info, result, fmt.Sprintf("获取节点列表成功，共 %d 条记录", total), duration)
}

// CreateNode 创建节点
func (h *NodeHandler) CreateNode(c *gin.Context) {
	var node models.Node
	if err := c.ShouldBindJSON(&node); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误", err.Error())
		return
	}

	if err := h.NodeService.Create(c.Request.Context(), &node); err != nil {
		logger.Error("创建节点失败", logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "创建节点失败", err.Error())
		return
	}

	response.Success(c, node)
}

// GetNode 获取节点详情
func (h *NodeHandler) GetNode(c *gin.Context) {
	id := c.Param("id")

	node, err := h.NodeService.GetByID(c.Request.Context(), id)
	if err != nil {
		logger.Error("获取节点详情失败", logger.String("id", id), logger.Err(err))
		response.Error(c, http.StatusNotFound, 404, "节点不存在", nil)
		return
	}

	response.Success(c, node)
}

// UpdateNode 更新节点
func (h *NodeHandler) UpdateNode(c *gin.Context) {
	id := c.Param("id")

	var node models.Node
	if err := c.ShouldBindJSON(&node); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误", err.Error())
		return
	}

	if err := h.NodeService.Update(c.Request.Context(), id, &node); err != nil {
		logger.Error("更新节点失败", logger.String("id", id), logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "更新节点失败", err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteNode 删除节点
func (h *NodeHandler) DeleteNode(c *gin.Context) {
	id := c.Param("id")

	if err := h.NodeService.Delete(c.Request.Context(), id); err != nil {
		logger.Error("删除节点失败", logger.String("id", id), logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "删除节点失败", err.Error())
		return
	}

	response.Success(c, nil)
}

// GetNodeStatus 获取节点状态
func (h *NodeHandler) GetNodeStatus(c *gin.Context) {
	id := c.Param("id")

	node, err := h.NodeService.GetStatus(c.Request.Context(), id)
	if err != nil {
		logger.Error("获取节点状态失败", logger.String("id", id), logger.Err(err))
		response.Error(c, http.StatusNotFound, 404, "节点不存在", nil)
		return
	}

	response.Success(c, node)
}

// RestartNode 重启节点
func (h *NodeHandler) RestartNode(c *gin.Context) {
	id := c.Param("id")

	if err := h.NodeService.RestartNode(c.Request.Context(), id); err != nil {
		logger.Error("重启节点失败", logger.String("id", id), logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "重启节点失败", err.Error())
		return
	}

	response.Success(c, nil)
}

// UpdateNodeStatus 更新节点状态
func (h *NodeHandler) UpdateNodeStatus(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Status int `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误", err.Error())
		return
	}

	if err := h.NodeService.UpdateStatus(c.Request.Context(), id, map[string]interface{}{
		"status": req.Status,
	}); err != nil {
		logger.Error("更新节点状态失败", logger.String("id", id), logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "更新节点状态失败", err.Error())
		return
	}

	response.Success(c, nil)
}

// CheckNodesHealth 检查节点健康状态
func (h *NodeHandler) CheckNodesHealth(c *gin.Context) {
	info := h.GetHandlerInfo(c, "node", "check_nodes_health")

	defer h.RecoverPanic(c, info)

	// 获取查询参数
	nodeIDs := c.QueryArray("node_ids")
	timeout := c.DefaultQuery("timeout", "30s")

	h.LogRequest(c, info,
		logger.Strings("node_ids", nodeIDs),
		logger.String("timeout", timeout))

	h.SafeExecuteWithTimeout(c, info, 60*time.Second, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 45*time.Second)
		defer cancel()

		// 解析超时参数
		timeoutDuration, err := time.ParseDuration(timeout)
		if err != nil {
			timeoutDuration = 30 * time.Second
		}

		// 检查节点健康状态
		healthResults, err := h.NodeService.CheckNodesHealth(ctx, nodeIDs, timeoutDuration)
		if err != nil {
			return nil, fmt.Errorf("检查节点健康状态失败: %w", err)
		}

		// 统计健康状态
		healthyCount := 0
		unhealthyCount := 0
		for _, result := range healthResults {
			if result.IsHealthy {
				healthyCount++
			} else {
				unhealthyCount++
			}
		}

		return map[string]interface{}{
			"message":         "节点健康检查完成",
			"total_nodes":     len(healthResults),
			"healthy_count":   healthyCount,
			"unhealthy_count": unhealthyCount,
			"health_results":  healthResults,
			"checked_at":      time.Now(),
		}, nil
	}, "检查节点健康状态成功")
}

// GetNodeStats 获取节点性能统计数据
func (h *NodeHandler) GetNodeStats(c *gin.Context) {
	info := h.GetHandlerInfo(c, "node", "get_node_stats")

	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	timeRange := c.DefaultQuery("time_range", "1h")
	metrics := c.QueryArray("metrics") // cpu, memory, disk, network

	h.LogRequest(c, info,
		logger.String("node_id", id),
		logger.String("time_range", timeRange),
		logger.Strings("metrics", metrics))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("节点ID不能为空")
		}

		// 获取节点统计数据
		stats, err := h.NodeService.GetNodeStats(ctx, id, timeRange, metrics)
		if err != nil {
			return nil, fmt.Errorf("获取节点统计数据失败: %w", err)
		}

		return map[string]interface{}{
			"node_id":      id,
			"time_range":   timeRange,
			"metrics":      metrics,
			"stats":        stats,
			"generated_at": time.Now(),
		}, nil
	}, fmt.Sprintf("获取节点 %s 统计数据成功", id))
}

// UpdateNodeConfig 更新节点配置
func (h *NodeHandler) UpdateNodeConfig(c *gin.Context) {
	info := h.GetHandlerInfo(c, "node", "update_node_config")

	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	var req struct {
		Config  map[string]interface{} `json:"config" binding:"required"`
		Restart bool                   `json:"restart"`
		Comment string                 `json:"comment"`
	}

	if !h.ValidateRequest(c, info, &req) {
		return
	}

	userID := c.GetString("user_id")
	h.LogRequest(c, info,
		logger.String("node_id", id),
		logger.Bool("restart", req.Restart),
		logger.String("comment", req.Comment),
		logger.String("operator", userID))

	h.SafeExecuteWithTimeout(c, info, 60*time.Second, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 45*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("节点ID不能为空")
		}

		// 更新节点配置
		updateResult, err := h.NodeService.UpdateNodeConfig(ctx, id, req.Config, req.Restart, userID)
		if err != nil {
			return nil, fmt.Errorf("更新节点配置失败: %w", err)
		}

		return map[string]interface{}{
			"message":    "节点配置更新成功",
			"node_id":    id,
			"restart":    req.Restart,
			"updated_at": time.Now(),
			"operator":   userID,
			"result":     updateResult,
		}, nil
	}, fmt.Sprintf("更新节点 %s 配置成功", id))
}

// GetNodeConfig 获取节点配置
func (h *NodeHandler) GetNodeConfig(c *gin.Context) {
	info := h.GetHandlerInfo(c, "node", "get_node_config")

	defer h.RecoverPanic(c, info)

	id := c.Param("id")
	configType := c.Query("type") // suricata, system, network

	h.LogRequest(c, info,
		logger.String("node_id", id),
		logger.String("config_type", configType))

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		if id == "" {
			return nil, fmt.Errorf("节点ID不能为空")
		}

		// 获取节点配置
		config, err := h.NodeService.GetNodeConfig(ctx, id, configType)
		if err != nil {
			return nil, fmt.Errorf("获取节点配置失败: %w", err)
		}

		return map[string]interface{}{
			"node_id":      id,
			"config_type":  configType,
			"config":       config,
			"retrieved_at": time.Now(),
		}, nil
	}, fmt.Sprintf("获取节点 %s 配置成功", id))
}

// GetNodeStatistics 获取节点统计信息
func (h *NodeHandler) GetNodeStatistics(c *gin.Context) {
	info := h.GetHandlerInfo(c, "node", "get_statistics")

	defer h.RecoverPanic(c, info)

	h.SafeExecute(c, info, func() (interface{}, error) {
		ctx, cancel := h.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		return h.NodeService.GetNodeStatistics(ctx)
	}, "获取节点统计信息成功")
}

// RegisterNode 节点注册（公开接口，无需认证）
func (h *NodeHandler) RegisterNode(c *gin.Context) {
	var regData map[string]interface{}
	if err := c.ShouldBindJSON(&regData); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误", err.Error())
		fmt.Println("注册请求参数错误:", err.Error())
		return
	}

	node, err := h.NodeService.RegisterNode(c.Request.Context(), regData)
	if err != nil {
		logger.Error("节点注册失败", logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "节点注册失败", err.Error())
		fmt.Println("节点注册失败:", err.Error())
		return
	}

	logger.Info("节点注册成功",
		logger.String("node_name", node.Name),
		logger.String("node_ip", node.IP))

	response.Success(c, node)
}

// NodeHeartbeat 节点心跳（公开接口，无需认证）
func (h *NodeHandler) NodeHeartbeat(c *gin.Context) {
	nodeName := c.Param("name")
	if nodeName == "" {
		response.Error(c, http.StatusBadRequest, 400, "节点名称不能为空", nil)
		return
	}

	var heartbeatData map[string]interface{}
	if err := c.ShouldBindJSON(&heartbeatData); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误", err.Error())
		return
	}

	if err := h.NodeService.UpdateHeartbeat(c.Request.Context(), nodeName, heartbeatData); err != nil {
		logger.Error("更新节点心跳失败",
			logger.String("node_name", nodeName),
			logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "更新节点心跳失败", err.Error())
		return
	}

	response.Success(c, gin.H{
		"message":   "心跳更新成功",
		"node_name": nodeName,
		"timestamp": time.Now(),
	})
}

// UnregisterNode 节点注销（公开接口，无需认证）
func (h *NodeHandler) UnregisterNode(c *gin.Context) {
	nodeName := c.Param("name")
	if nodeName == "" {
		response.Error(c, http.StatusBadRequest, 400, "节点名称不能为空", nil)
		return
	}

	if err := h.NodeService.UnregisterNode(c.Request.Context(), nodeName); err != nil {
		logger.Error("节点注销失败",
			logger.String("node_name", nodeName),
			logger.Err(err))
		response.Error(c, http.StatusBadRequest, 400, "节点注销失败", err.Error())
		return
	}

	logger.Info("节点注销成功", logger.String("node_name", nodeName))

	response.Success(c, gin.H{
		"message":   "节点注销成功",
		"node_name": nodeName,
		"timestamp": time.Now(),
	})
}

// WebSocketHandler WebSocket处理器
func (h *NodeHandler) WebSocketHandler(c *gin.Context) {
	info := h.GetHandlerInfo(c, "node", "websocket_handler")

	defer h.RecoverPanic(c, info)

	nodeID := c.Param("id")
	h.LogRequest(c, info,
		logger.String("node_id", nodeID),
		logger.String("connection_type", "websocket"))

	h.SafeExecute(c, info, func() (interface{}, error) {
		// WebSocket功能暂未实现 - 返回模拟响应
		// 升级HTTP连接为WebSocket连接 - 暂时使用模拟数据
		// conn, err := h.NodeService.UpgradeToWebSocket(c.Writer, c.Request)
		// if err != nil {
		//     return nil, fmt.Errorf("升级WebSocket连接失败: %w", err)
		// }
		// defer conn.Close()

		// 建立与节点的实时连接
		// if err := h.NodeService.HandleNodeWebSocket(conn, nodeID); err != nil {
		//     return nil, fmt.Errorf("处理节点WebSocket连接失败: %w", err)
		// }

		return map[string]interface{}{
			"message":      "WebSocket连接功能开发中",
			"node_id":      nodeID,
			"connected_at": time.Now(),
			"status":       "not_implemented",
		}, nil
	}, fmt.Sprintf("建立与节点 %s 的WebSocket连接功能开发中", nodeID))
}
