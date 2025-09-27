<template>
  <div class="page-container">
    <!-- 页面标题区域 -->
    <div class="page-header">
      <div class="header-content">
        <h1 class="page-title">
          <el-icon class="title-icon"><DataAnalysis /></el-icon>
          高级分析
        </h1>
        <p class="page-subtitle">深度分析网络流量和安全威胁</p>
      </div>
      <div class="header-actions">
        <el-select v-model="analysisType" placeholder="选择分析类型" style="width: 180px">
          <el-option label="流量分析" value="traffic" />
          <el-option label="威胁情报分析" value="threat" />
          <el-option label="异常行为分析" value="behavior" />
        </el-select>
      </div>
    </div>

    <!-- 过滤器区域 -->
    <div class="filter-container">
      <el-date-picker
        v-model="filterForm.timeRange"
        type="daterange"
        range-separator="至"
        start-placeholder="开始日期"
        end-placeholder="结束日期"
        format="YYYY-MM-DD"
        value-format="YYYY-MM-DD"
        class="filter-item"
      />
      <el-input 
        v-model="filterForm.ip" 
        placeholder="输入IP地址" 
        class="filter-item"
        style="width: 200px"
      />
      <el-button type="primary" @click="handleAnalyze" class="filter-item btn-gradient-primary">
        <el-icon><Search /></el-icon>
        分析
      </el-button>
      <el-button @click="resetFilter" class="filter-item">
        <el-icon><RefreshRight /></el-icon>
        重置
      </el-button>
    </div>
    <!-- 分析结果区域 -->
    <div v-if="isAnalyzing" class="card-container">
      <div class="analysis-loading">
        <el-skeleton :rows="10" animated />
      </div>
    </div>
    
    <div v-else-if="hasAnalysisResult" class="analysis-result">
      <!-- 图表区域 -->
      <el-row :gutter="24" class="chart-row">
        <el-col :span="12">
          <div class="card-container">
            <div class="section-header">
              <h3 class="section-title">流量趋势</h3>
            </div>
            <div class="chart-container" ref="trafficTrendChart"></div>
          </div>
        </el-col>
        <el-col :span="12">
          <div class="card-container">
            <div class="section-header">
              <h3 class="section-title">协议分布</h3>
            </div>
            <div class="chart-container" ref="protocolChart"></div>
          </div>
        </el-col>
      </el-row>
      
      <!-- 数据表格 -->
      <div class="table-container">
        <div class="table-header">
          <h3 class="table-title">详细数据</h3>
          <el-button type="primary" size="small" @click="exportData">导出数据</el-button>
        </div>
        <el-table :data="tableData" style="width: 100%" :header-cell-style="{background:'#f5f7fa'}">
          <el-table-column prop="timestamp" label="时间" width="180" />
          <el-table-column prop="source_ip" label="源IP" width="150" />
          <el-table-column prop="destination_ip" label="目标IP" width="150" />
          <el-table-column prop="protocol" label="协议" width="100" />
          <el-table-column prop="bytes" label="流量(字节)" width="120" />
          <el-table-column prop="packets" label="数据包数" width="120" />
          <el-table-column prop="duration" label="持续时间(秒)" width="150" />
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <el-tag :type="scope.row.status === 'normal' ? 'success' : 'danger'">
                {{ scope.row.status === 'normal' ? '正常' : '异常' }}
              </el-tag>
            </template>
          </el-table-column>
        </el-table>
      </div>
      
      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </div>
    
    <div v-else class="card-container">
      <div class="empty-data">
        <el-empty description="暂无分析数据，请选择分析条件并点击分析按钮" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import * as echarts from 'echarts'

// 分析类型
const analysisType = ref('traffic')

// 筛选表单
const filterForm = reactive({
  timeRange: [],
  ip: ''
})

// 分析状态
const isAnalyzing = ref(false)
const hasAnalysisResult = ref(false)

// 图表引用
const trafficTrendChart = ref(null)
const protocolChart = ref(null)
let trafficTrendChartInstance = null
let protocolChartInstance = null

// 表格数据
const tableData = ref([])
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)

// 重置筛选条件
const resetFilter = () => {
  filterForm.timeRange = []
  filterForm.ip = ''
}

// 执行分析
const handleAnalyze = () => {
  isAnalyzing.value = true
  hasAnalysisResult.value = false
  
  // 模拟API调用
  setTimeout(() => {
    isAnalyzing.value = false
    hasAnalysisResult.value = true
    
    // 模拟数据
    initCharts()
    initTableData()
  }, 1500)
}

// 初始化图表
const initCharts = () => {
  // 确保DOM已经渲染
  setTimeout(() => {
    // 流量趋势图
    if (trafficTrendChart.value) {
      trafficTrendChartInstance = echarts.init(trafficTrendChart.value)
      const trafficOption = {
        tooltip: {
          trigger: 'axis'
        },
        xAxis: {
          type: 'category',
          data: ['00:00', '03:00', '06:00', '09:00', '12:00', '15:00', '18:00', '21:00']
        },
        yAxis: {
          type: 'value'
        },
        series: [{
          data: [120, 200, 150, 80, 70, 110, 130, 100],
          type: 'line',
          smooth: true
        }]
      }
      trafficTrendChartInstance.setOption(trafficOption)
    }
    
    // 协议分布图
    if (protocolChart.value) {
      protocolChartInstance = echarts.init(protocolChart.value)
      const protocolOption = {
        tooltip: {
          trigger: 'item'
        },
        legend: {
          orient: 'vertical',
          left: 'left'
        },
        series: [
          {
            name: '协议分布',
            type: 'pie',
            radius: '50%',
            data: [
              { value: 1048, name: 'TCP' },
              { value: 735, name: 'UDP' },
              { value: 580, name: 'ICMP' },
              { value: 484, name: 'HTTP' },
              { value: 300, name: 'DNS' }
            ],
            emphasis: {
              itemStyle: {
                shadowBlur: 10,
                shadowOffsetX: 0,
                shadowColor: 'rgba(0, 0, 0, 0.5)'
              }
            }
          }
        ]
      }
      protocolChartInstance.setOption(protocolOption)
    }
  }, 0)
}

// 初始化表格数据
const initTableData = () => {
  // 模拟数据
  tableData.value = Array.from({ length: 10 }).map((_, index) => ({
    timestamp: `2023-08-${10 + index} 12:${index * 5}:00`,
    source_ip: `192.168.1.${index + 10}`,
    destination_ip: `10.0.0.${index + 1}`,
    protocol: ['TCP', 'UDP', 'HTTP', 'DNS', 'ICMP'][index % 5],
    bytes: Math.floor(Math.random() * 10000),
    packets: Math.floor(Math.random() * 100),
    duration: (Math.random() * 60).toFixed(2),
    status: Math.random() > 0.2 ? 'normal' : 'abnormal'
  }))
  total.value = 100
}

// 导出数据
const exportData = () => {
  // 实现导出功能
  console.log('导出数据')
}

// 分页处理
const handleSizeChange = (size) => {
  pageSize.value = size
  // 重新加载数据
}

const handleCurrentChange = (page) => {
  currentPage.value = page
  // 重新加载数据
}

// 组件挂载时
onMounted(() => {
  // 初始化
})

// 组件卸载时清理图表实例
onUnmounted(() => {
  if (trafficTrendChartInstance) {
    trafficTrendChartInstance.dispose()
  }
  if (protocolChartInstance) {
    protocolChartInstance.dispose()
  }
})
</script>

<style scoped>
.analysis-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-container {
  margin-bottom: 20px;
}

.chart-row {
  margin-bottom: 20px;
}

.chart-container {
  height: 300px;
}

.data-table-card {
  margin-top: 20px;
}

.pagination-container {
  margin-top: 20px;
  text-align: right;
}

.analysis-loading {
  padding: 20px 0;
}

.empty-data {
  padding: 40px 0;
  text-align: center;
}
</style>