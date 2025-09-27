<template>
  <div class="app-container">
    <!-- 返回按钮 -->
    <div class="back-container">
      <el-button icon="el-icon-back" @click="goBack">返回节点列表</el-button>
    </div>

    <!-- 节点基本信息卡片 -->
    <el-card class="box-card" v-loading="loading">
      <template #header>
        <div class="card-header">
          <span>节点基本信息</span>
          <el-button type="primary" size="small" @click="handleUpdate">编辑</el-button>
        </div>
      </template>
      <div class="node-info" v-if="nodeInfo">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="节点ID">{{ nodeInfo.id }}</el-descriptions-item>
          <el-descriptions-item label="节点名称">{{ nodeInfo.name }}</el-descriptions-item>
          <el-descriptions-item label="IP地址">{{ nodeInfo.ip }}</el-descriptions-item>
          <el-descriptions-item label="端口">{{ nodeInfo.port }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="getStatusType(nodeInfo.status)">{{ getStatusText(nodeInfo.status) }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="Suricata版本">{{ nodeInfo.version || '未知' }}</el-descriptions-item>
          <el-descriptions-item label="最后在线时间">{{ formatDate(nodeInfo.lastSeen) }}</el-descriptions-item>
          <el-descriptions-item label="配置文件路径">{{ nodeInfo.configPath || '未设置' }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ formatDate(nodeInfo.createTime) }}</el-descriptions-item>
          <el-descriptions-item label="更新时间">{{ formatDate(nodeInfo.updateTime) }}</el-descriptions-item>
        </el-descriptions>
      </div>
    </el-card>

    <!-- 性能监控卡片 -->
    <el-card class="box-card" v-loading="statsLoading">
      <template #header>
        <div class="card-header">
          <span>性能监控</span>
          <el-select v-model="period" placeholder="选择时间段" size="small" @change="fetchNodeStats">
            <el-option label="最近1小时" value="hour" />
            <el-option label="最近24小时" value="day" />
            <el-option label="最近7天" value="week" />
            <el-option label="最近30天" value="month" />
          </el-select>
        </div>
      </template>
      <div class="charts-container">
        <el-row :gutter="20">
          <el-col :span="12">
            <div class="chart-wrapper">
              <h4>CPU使用率 (%)</h4>
              <div ref="cpuChart" class="chart"></div>
            </div>
          </el-col>
          <el-col :span="12">
            <div class="chart-wrapper">
              <h4>内存使用率 (%)</h4>
              <div ref="memoryChart" class="chart"></div>
            </div>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <div class="chart-wrapper">
              <h4>网络流量 (Mbps)</h4>
              <div ref="networkChart" class="chart"></div>
            </div>
          </el-col>
          <el-col :span="12">
            <div class="chart-wrapper">
              <h4>告警数量</h4>
              <div ref="alertsChart" class="chart"></div>
            </div>
          </el-col>
        </el-row>
      </div>
    </el-card>

    <!-- 操作按钮区域 -->
    <div class="action-container">
      <el-button type="primary" @click="handleRestart">重启服务</el-button>
      <el-button type="warning" @click="handleConfig">配置管理</el-button>
      <el-button type="danger" @click="handleDelete">删除节点</el-button>
    </div>

    <!-- 节点表单对话框 -->
    <!-- <el-dialog title="编辑节点" :visible.sync="dialogFormVisible" v-if="dialogFormVisible"> -->
    <el-dialog title="编辑节点" v-model="dialogFormVisible" :title="textMap[dialogStatus]" :key="dialogStatus">
      <el-form ref="dataForm" :rules="rules" :model="temp" label-position="left" label-width="100px">
        <el-form-item label="节点名称" prop="name">
          <el-input v-model="temp.name" placeholder="请输入节点名称" />
        </el-form-item>
        <el-form-item label="IP地址" prop="ip">
          <el-input v-model="temp.ip" placeholder="请输入IP地址" />
        </el-form-item>
        <el-form-item label="端口" prop="port">
          <el-input v-model.number="temp.port" placeholder="请输入端口号" />
        </el-form-item>
        <el-form-item label="配置文件路径" prop="configPath">
          <el-input v-model="temp.configPath" placeholder="请输入配置文件路径" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="temp.description" type="textarea" :rows="3" placeholder="请输入描述信息" />
        </el-form-item>
      </el-form>
      <div slot="footer" class="dialog-footer">
        <el-button @click="dialogFormVisible = false">取消</el-button>
        <el-button type="primary" @click="updateData">确认</el-button>
      </div>
    </el-dialog>

    <!-- 配置管理对话框 -->
    <el-dialog title="配置管理" v-model="configDialogVisible" width="80%">
      <div class="config-editor">
        <el-alert
          title="提示：修改配置后需要重启服务才能生效"
          type="warning"
          :closable="false"
          show-icon
          style="margin-bottom: 15px"
        />
        <el-form>
          <el-form-item>
            <el-input
              v-model="configContent"
              type="textarea"
              :rows="25"
              :autosize="{ minRows: 25, maxRows: 50 }"
              placeholder="配置内容"
              font-family="monospace"
            />
          </el-form-item>
        </el-form>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="configDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="saveConfig">保存配置</el-button>
          <el-button type="warning" @click="saveConfigAndRestart">保存并重启</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { getNodeDetail, updateNode, deleteNode, restartNodeService, updateNodeConfig, getNodeStats, getNodeConfig} from '@/api/nodes'
import { formatDate } from '@/utils'
import * as echarts from 'echarts'

export default {
  name: 'NodeDetail',
  data() {
    return {
      nodeId: null,
      nodeInfo: null,
      loading: false,
      statsLoading: false,
      period: 'hour',
      charts: {
        cpu: null,
        memory: null,
        network: null,
        alerts: null
      },
      dialogFormVisible: false,
      configDialogVisible: false,
      configContent: '',
      temp: {
        id: undefined,
        name: '',
        ip: '',
        port: 0,
        configPath: '',
        description: '',
        status: 0
      },
      rules: {
        name: [{ required: true, message: '请输入节点名称', trigger: 'blur' }],
        ip: [{ required: true, message: '请输入IP地址', trigger: 'blur' },
            { pattern: /^((25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$/, message: 'IP地址格式不正确', trigger: 'blur' }],
        port: [{ required: true, message: '请输入端口号', trigger: 'blur' },
          { type: 'number', min: 1, max: 65535, message: '端口号必须在1-65535之间', trigger: 'blur' }]
      }
    }
  },
  created() {
    this.nodeId = this.$route.params.id
    this.fetchNodeDetail()
  },
  mounted() {
    this.fetchNodeStats()
  },
  methods: {
    formatDate,
    goBack() {
      this.$router.push('/nodes')
    },
    getStatusText(status) {
      const statusMap = {
        0: '离线',
        1: '在线',
        2: '异常'
      }
      return statusMap[status] || '未知'
    },
    getStatusType(status) {
      const statusTypeMap = {
        0: 'info',
        1: 'success',
        2: 'danger'
      }
      return statusTypeMap[status] || ''
    },
    fetchNodeDetail() {
      this.loading = true
      getNodeDetail(this.nodeId).then(response => {
        this.nodeInfo = response.data
        this.loading = false
      }).catch(() => {
        this.loading = false
      })
    },
    fetchNodeStats() {
      this.statsLoading = true
      getNodeStats(this.nodeId, this.period).then(response => {
        const data = response.data
        this.renderCharts(data)
        this.statsLoading = false
      }).catch(() => {
        // 如果API调用失败，使用模拟数据
        const mockData = this.generateMockData()
        this.renderCharts(mockData)
        this.statsLoading = false
      })
    },
    formatChartTime(timeStr) {
      // 处理ISO 8601格式的时间字符串
      if (typeof timeStr === 'string') {
        const date = new Date(timeStr)
        return this.formatDate(date, 'MM-dd hh:mm')
      }
      // 处理Date对象
      if (timeStr instanceof Date) {
        return this.formatDate(timeStr, 'MM-dd hh:mm')
      }
      return ''
    },
    generateMockData() {
      // 生成模拟数据
      const data = {
        cpu: [],
        memory: [],
        network: [],
        alerts: []
      }
      
      const now = new Date()
      const count = this.period === 'hour' ? 60 : this.period === 'day' ? 24 : this.period === 'week' ? 7 : 30
      const interval = this.period === 'hour' ? 60 * 1000 : this.period === 'day' ? 60 * 60 * 1000 : this.period === 'week' ? 24 * 60 * 60 * 1000 : 24 * 60 * 60 * 1000
      
      for (let i = 0; i < count; i++) {
        const time = new Date(now.getTime() - (count - i) * interval)
        data.cpu.push({
          time: time,
          value: Math.random() * 50 + 10 // 10-60%的CPU使用率
        })
        data.memory.push({
          time: time,
          value: Math.random() * 40 + 30 // 30-70%的内存使用率
        })
        data.network.push({
          time: time,
          in: Math.random() * 100, // 入站流量 Mbps
          out: Math.random() * 50 // 出站流量 Mbps
        })
        data.alerts.push({
          time: time,
          value: Math.floor(Math.random() * 10) // 0-10个告警
        })
      }
      
      return data
    },
    renderCharts(data) {
      // 渲染CPU使用率图表
      if (!this.charts.cpu) {
        this.charts.cpu = echarts.init(this.$refs.cpuChart)
      }
      this.charts.cpu.setOption({
        tooltip: {
          trigger: 'axis',
          formatter: '{b}<br />{a}: {c}%'
        },
        xAxis: {
          type: 'category',
          data: data.cpu.map(item => this.formatChartTime(item.time))
        },
        yAxis: {
          type: 'value',
          min: 0,
          max: 100,
          axisLabel: {
            formatter: '{value}%'
          }
        },
        series: [{
          name: 'CPU使用率',
          type: 'line',
          smooth: true,
          data: data.cpu.map(item => item.value),
          areaStyle: {}
        }]
      })
      
      // 渲染内存使用率图表
      if (!this.charts.memory) {
        this.charts.memory = echarts.init(this.$refs.memoryChart)
      }
      this.charts.memory.setOption({
        tooltip: {
          trigger: 'axis',
          formatter: '{b}<br />{a}: {c}%'
        },
        xAxis: {
          type: 'category',
          data: data.memory.map(item => this.formatChartTime(item.time))
        },
        yAxis: {
          type: 'value',
          min: 0,
          max: 100,
          axisLabel: {
            formatter: '{value}%'
          }
        },
        series: [{
          name: '内存使用率',
          type: 'line',
          smooth: true,
          data: data.memory.map(item => item.value),
          areaStyle: {}
        }]
      })
      
      // 渲染网络流量图表
      if (!this.charts.network) {
        this.charts.network = echarts.init(this.$refs.networkChart)
      }
      this.charts.network.setOption({
        tooltip: {
          trigger: 'axis'
        },
        legend: {
          data: ['入站流量', '出站流量']
        },
        xAxis: {
          type: 'category',
          data: data.network.map(item => this.formatChartTime(item.time))
        },
        yAxis: {
          type: 'value',
          axisLabel: {
            formatter: '{value} Mbps'
          }
        },
        series: [
          {
            name: '入站流量',
            type: 'line',
            smooth: true,
            data: data.network.map(item => item.in),
            areaStyle: {}
          },
          {
            name: '出站流量',
            type: 'line',
            smooth: true,
            data: data.network.map(item => item.out),
            areaStyle: {}
          }
        ]
      })
      
      // 渲染告警数量图表
      if (!this.charts.alerts) {
        this.charts.alerts = echarts.init(this.$refs.alertsChart)
      }
      this.charts.alerts.setOption({
        tooltip: {
          trigger: 'axis'
        },
        xAxis: {
          type: 'category',
          data: data.alerts.map(item => this.formatChartTime(item.time))
        },
        yAxis: {
          type: 'value',
          minInterval: 1
        },
        series: [{
          name: '告警数量',
          type: 'bar',
          data: data.alerts.map(item => item.value),
          itemStyle: {
            color: '#F56C6C'
          }
        }]
      })
    },
    handleUpdate() {
      this.temp = Object.assign({}, this.nodeInfo)
      this.dialogFormVisible = true
      this.$nextTick(() => {
        this.$refs['dataForm'].clearValidate()
      })
    },
    updateData() {
      this.$refs['dataForm'].validate((valid) => {
        if (valid) {
          const tempData = Object.assign({}, this.temp)
          updateNode(tempData.id, tempData).then(() => {
            this.dialogFormVisible = false
            this.$notify({
              title: '成功',
              message: '更新成功',
              type: 'success',
              duration: 2000
            })
            this.fetchNodeDetail()
          })
        }
      })
    },
    handleDelete() {
      this.$confirm('确认删除该节点吗?', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        deleteNode(this.nodeId).then(() => {
          this.$notify({
            title: '成功',
            message: '删除成功',
            type: 'success',
            duration: 2000
          })
          this.goBack()
        })
      })
    },
    handleRestart() {
      this.$confirm('确认重启该节点的服务吗?', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        restartNodeService(this.nodeId).then(() => {
          this.$notify({
            title: '成功',
            message: '重启服务指令已发送',
            type: 'success',
            duration: 2000
          })
        })
      })
    },

    handleConfig() {
      this.configDialogVisible = true
      this.loadNodeConfig()
    },
    loadNodeConfig() {
      getNodeConfig(this.nodeId).then(response => {
        console.log('完整响应数据:', response); // 添加调试日志
        
        // 检查响应数据结构
        if (response.data && response.data.config) {
          console.log('配置数据:', response.data.config); // 添加调试日志
          
          // 直接使用file_content字段的内容
          if (response.data.config.file_content) {
            this.configContent = response.data.config.file_content;
          } else {
            throw new Error('配置文件内容不存在');
          }
        } else {
          throw new Error('返回数据格式不正确');
        }
      }).catch(error => {
        this.$notify({
          title: '错误',
          message: '获取配置失败：' + (error.message || '未知错误'),
          type: 'error',
          duration: 5000
        })
      })
    },
    saveConfig() {
      // 构造请求体，匹配后端期望的数据格式
      const requestBody = {
        config: {
          file_content: this.configContent
        },
        restart: false,
        comment: "通过前端更新Suricata配置文件"
      }
      
      updateNodeConfig(this.nodeId, requestBody).then(() => {
        this.configDialogVisible = false
        this.$notify({
          title: '成功',
          message: '配置已更新',
          type: 'success',
          duration: 2000
        })
      }).catch(error => {
        this.$notify({
          title: '错误',
          message: '保存配置失败：' + (error.message || '未知错误'),
          type: 'error',
          duration: 5000
        })
      })
    },
    saveConfigAndRestart() {
      // 构造请求体，设置重启标志为true
      const requestBody = {
        config: {
          file_content: this.configContent
        },
        restart: true,
        comment: "通过前端更新Suricata配置文件并重启服务"
      }
      
      updateNodeConfig(this.nodeId, requestBody).then(() => {
        this.configDialogVisible = false
        this.$notify({
          title: '成功',
          message: '配置已更新并已发送重启指令',
          type: 'success',
          duration: 3000
        })
      }).catch(error => {
        this.$notify({
          title: '错误',
          message: '保存配置并重启失败：' + (error.message || '未知错误'),
          type: 'error',
          duration: 5000
        })
      })
    }
  }
}
</script>

<style scoped>
.app-container {
  padding: 20px;
}
.back-container {
  margin-bottom: 20px;
}
.box-card {
  margin-bottom: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.chart-wrapper {
  padding: 10px;
  margin-bottom: 20px;
}
.chart {
  width: 100%;
  height: 300px;
}
.action-container {
  margin-top: 20px;
  text-align: center;
}
.action-container .el-button {
  margin: 0 10px;
}
.config-editor :deep(.el-textarea__inner) {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', 'Consolas', 'source-code-pro', monospace;
  font-size: 14px;
  line-height: 1.5;
  padding: 12px;
  white-space: pre;
  tab-size: 2;
  -moz-tab-size: 2;
  overflow-x: auto;
  color: #333;
  background-color: #f8f8f8;
}
</style>