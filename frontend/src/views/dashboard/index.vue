<template>
  <div class="dashboard-container">
    <!-- 页面标题区域 -->
    <div class="page-header">
      <div class="header-content">
        <h1 class="page-title">
          <el-icon class="title-icon"><Odometer /></el-icon>
          仪表板
        </h1>
        <p class="page-subtitle">实时监控系统状态和安全告警</p>
      </div>
      <div class="header-actions">
        <el-button type="primary" @click="loadDashboardData" :loading="loading">
          <el-icon><RefreshRight /></el-icon>
          刷新数据
        </el-button>
      </div>
    </div>

    <!-- 统计卡片区域 -->
    <div class="stats-section">
      <div class="section-title">
        <h2>系统概览</h2>
        <span class="section-subtitle">关键指标实时监控</span>
      </div>
      <el-row :gutter="24" class="stats-cards">
        <el-col :span="6" v-for="(item, index) in statCards" :key="index">
          <div class="stat-card" :class="`stat-card-${item.type}`">
            <div class="stat-card-content">
              <div class="stat-value">{{ item.value }}</div>
              <div class="stat-title">{{ item.title }}</div>
              <div class="stat-trend" v-if="item.trend">
                <el-icon class="trend-icon" :class="item.trend > 0 ? 'trend-up' : 'trend-down'">
                  <ArrowUp v-if="item.trend > 0" />
                  <ArrowDown v-else />
                </el-icon>
                <span class="trend-text">{{ Math.abs(item.trend) }}%</span>
              </div>
            </div>
            <div class="stat-icon">
              <el-icon><component :is="item.icon"></component></el-icon>
            </div>
          </div>
        </el-col>
      </el-row>
    </div>

    <!-- 图表区域 -->
    <div class="charts-section">
      <el-row :gutter="24">
        <!-- 告警趋势图 -->
        <el-col :span="16">
          <div class="chart-card">
            <div class="card-header">
              <div class="header-left">
                <h3 class="card-title">
                  <el-icon><TrendCharts /></el-icon>
                  告警趋势
                </h3>
                <span class="card-subtitle">安全告警变化趋势</span>
              </div>
              <div class="header-right">
                <el-radio-group v-model="timeRange" size="small" class="time-range-selector">
                  <el-radio-button label="today">今日</el-radio-button>
                  <el-radio-button label="7d">近7天</el-radio-button>
                  <el-radio-button label="30d">近30天</el-radio-button>
                </el-radio-group>
              </div>
            </div>
            <div class="chart-container" ref="alertTrendChart"></div>
          </div>
        </el-col>

        <!-- 告警类型分布 -->
        <el-col :span="8">
          <div class="chart-card">
            <div class="card-header">
              <div class="header-left">
                <h3 class="card-title">
                  <el-icon><PieChart /></el-icon>
                  告警类型分布
                </h3>
                <span class="card-subtitle">各类型告警占比</span>
              </div>
            </div>
            <div class="chart-container" ref="alertTypeChart"></div>
          </div>
        </el-col>
      </el-row>
    </div>

    <!-- 最新告警列表 -->
    <div class="alerts-section">
      <div class="section-header">
        <div class="header-left">
          <h2 class="section-title">
            <el-icon><Warning /></el-icon>
            最新告警
          </h2>
          <span class="section-subtitle">实时安全告警信息</span>
        </div>
        <div class="header-right">
          <el-button type="primary" @click="viewAllAlerts">
            查看全部告警
            <el-icon><ArrowRight /></el-icon>
          </el-button>
        </div>
      </div>
      <div class="alerts-table-wrapper">
        <el-table 
          :data="latestAlerts" 
          class="alerts-table"
          :header-cell-style="{background:'#fafafa', color: '#333'}"
          stripe
        >
          <el-table-column prop="timestamp" label="时间" width="180" />
          <el-table-column prop="source_ip" label="源IP" width="150" />
          <el-table-column prop="destination_ip" label="目标IP" width="150" />
          <el-table-column prop="alert_type" label="告警类型" width="150">
            <template #default="scope">
              <el-tag :type="getAlertTypeTag(scope.row.alert_type)" effect="light">
                {{ scope.row.alert_type }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="severity" label="严重程度" width="100">
            <template #default="scope">
              <el-tag :type="getSeverityTag(scope.row.severity)" effect="light">
                {{ scope.row.severity }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="message" label="告警信息" />
          <el-table-column label="操作" width="120">
            <template #default="scope">
              <el-button type="primary" link size="small" @click="viewAlertDetail(scope.row.id)">
                查看详情
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, onUnmounted, watch, nextTick, shallowRef } from 'vue'
import { useRouter } from 'vue-router'
import { 
  getDashboardStats, 
  getAlertTrend, 
  getThreatLandscape, 
  getLatestAlerts 
} from '@/api/dashboard'
import { ElMessage } from 'element-plus'
import Cookies from 'js-cookie'

const router = useRouter()
const alertTrendChartInstance = shallowRef(null)
const alertTypeChartInstance = shallowRef(null)
const alertTrendChart = ref(null)
const alertTypeChart = ref(null)
// 后端期望 time_range 值：today/7d/30d 等，这里映射
const timeRange = ref('7d')
const loading = ref(false)

// 统计卡片数据 - 改为响应式数据
const statCards = reactive([
  { 
    title: '今日告警', 
    value: 0, 
    type: 'danger', 
    icon: 'Warning', 
    key: 'todayAlerts',
    trend: 12
  },
  { 
    title: '活跃节点', 
    value: 0, 
    type: 'success', 
    icon: 'Monitor', 
    key: 'activeNodes',
    trend: -5
  },
  { 
    title: '规则总数', 
    value: 0, 
    type: 'primary', 
    icon: 'Files', 
    key: 'totalRules',
    trend: 8
  },
  { 
    title: '白名单数', 
    value: 0, 
    type: 'info', 
    icon: 'List', 
    key: 'whitelistCount',
    trend: 3
  }
])

// 最新告警数据 - 改为空数组，从API获取
const latestAlerts = ref([])

// 加载仪表板数据
const loadDashboardData = async () => {
  loading.value = true
  console.log('开始加载仪表板数据')
  try {
    // 并行加载所有数据
    const [statsRes, alertsRes] = await Promise.all([
      getDashboardStats(),
      getLatestAlerts(10)
    ])
    
    console.log('仪表板数据响应:', { statsRes, alertsRes })
    
    // 更新统计卡片数据
    if (statsRes.code === 0) {
      const statsData = statsRes.data
      statCards.forEach(card => {
        if (statsData[card.key] !== undefined) {
          card.value = statsData[card.key]
        }
      })
    }
    
    // 更新最新告警数据
    if (alertsRes.code === 0) {
      latestAlerts.value = alertsRes.data?.records || []
    }
    
  } catch (error) {
    console.error('加载仪表板数据失败:', error)
    ElMessage.error('加载仪表板数据失败')
  } finally {
    loading.value = false
  }
}

// 加载告警趋势数据
const loadAlertTrendData = async () => {
  try {
    const res = await getAlertTrend(timeRange.value)
    if (res.code === 0) {
      updateAlertTrendChart(res.data)
    }
  } catch (error) {
    console.error('加载告警趋势数据失败:', error)
    ElMessage.error('加载告警趋势数据失败')
  }
}

// 加载告警类型分布数据
const loadAlertTypeData = async () => {
  try {
    const res = await getThreatLandscape()
    if (res.code === 0) {
      const levels = res.data?.threatLevels || []
      // 适配为 [{name, value}]
      const pie = levels.map(l => ({ name: l.name, value: l.value }))
      updateAlertTypeChart(pie)
    }
  } catch (error) {
    console.error('加载告警类型分布数据失败:', error)
    ElMessage.error('加载告警类型分布数据失败')
  }
}

// 更新告警趋势图表
const updateAlertTrendChart = (data) => {
  if (!alertTrendChartInstance.value) return
  
  const option = {
    tooltip: {
      trigger: 'axis'
    },
    legend: {
      data: ['高危告警', '中危告警', '低危告警']
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: data.timeLabels || []
    },
    yAxis: {
      type: 'value'
    },
    series: [
      {
        name: '高危告警',
        type: 'line',
        stack: '总量',
        data: data.highAlerts || [],
        itemStyle: {
          color: '#f56c6c'
        }
      },
      {
        name: '中危告警',
        type: 'line',
        stack: '总量',
        data: data.mediumAlerts || [],
        itemStyle: {
          color: '#e6a23c'
        }
      },
      {
        name: '低危告警',
        type: 'line',
        stack: '总量',
        data: data.lowAlerts || [],
        itemStyle: {
          color: '#909399'
        }
      }
    ]
  }
  
  alertTrendChartInstance.value.setOption(option)
}

// 更新告警类型分布图表
const updateAlertTypeChart = (data) => {
  if (!alertTypeChartInstance.value) return
  
  const option = {
    tooltip: {
      trigger: 'item',
      formatter: '{a} <br/>{b}: {c} ({d}%)'
    },
    legend: {
      orient: 'vertical',
      left: 10,
      data: data.map(item => item.name)
    },
    series: [
      {
        name: '告警类型',
        type: 'pie',
        radius: ['50%', '70%'],
        avoidLabelOverlap: false,
        itemStyle: {
          borderRadius: 10,
          borderColor: '#fff',
          borderWidth: 2
        },
        label: {
          show: false,
          position: 'center'
        },
        emphasis: {
          label: {
            show: true,
            fontSize: '18',
            fontWeight: 'bold'
          }
        },
        labelLine: {
          show: false
        },
        data: data
      }
    ]
  }
  
  alertTypeChartInstance.value.setOption(option)
}

// 监听时间范围变化
watch(timeRange, () => {
  loadAlertTrendData()
})

// 初始化图表
// 初始化图表
onMounted(async () => {
  await nextTick()
  
  // 检查token是否存在，如果不存在则等待
  let retryCount = 0
  const maxRetries = 10
  const checkToken = () => {
    const token = Cookies.get('token')
    console.log('检查token:', token ? '存在' : '不存在', '重试次数:', retryCount)
    
    if (token || retryCount >= maxRetries) {
      // token存在或达到最大重试次数，开始初始化
      initializeDashboard()
    } else {
      // token不存在，继续等待
      retryCount++
      setTimeout(checkToken, 100)
    }
  }
  
  checkToken()
})

const initializeDashboard = async () => {
  await Promise.all([
    initAlertTrendChart(),
    initAlertTypeChart()
  ])
  
  // 加载数据
  loadDashboardData()
  loadAlertTrendData()
  loadAlertTypeData()
  
  // 监听窗口大小变化
  window.addEventListener('resize', handleResize)
  startAutoRefresh()
}

onUnmounted(() => {
  // 销毁图表实例
  if (alertTrendChartInstance.value) {
    alertTrendChartInstance.value.dispose()
  }
  if (alertTypeChartInstance.value) {
    alertTypeChartInstance.value.dispose()
  }
  
  // 移除事件监听
  window.removeEventListener('resize', handleResize)
  stopAutoRefresh()
})

// 初始化告警趋势图
const initAlertTrendChart = async () => {
  const echarts = await import('echarts')
  alertTrendChartInstance.value = echarts.init(alertTrendChart.value)
  
  const option = {
    tooltip: {
      trigger: 'axis'
    },
    legend: {
      data: ['高危告警', '中危告警', '低危告警']
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: ['周一', '周二', '周三', '周四', '周五', '周六', '周日']
    },
    yAxis: {
      type: 'value'
    },
    series: [
      {
        name: '高危告警',
        type: 'line',
        stack: '总量',
        data: [120, 132, 101, 134, 90, 230, 210],
        itemStyle: {
          color: '#f56c6c'
        }
      },
      {
        name: '中危告警',
        type: 'line',
        stack: '总量',
        data: [220, 182, 191, 234, 290, 330, 310],
        itemStyle: {
          color: '#e6a23c'
        }
      },
      {
        name: '低危告警',
        type: 'line',
        stack: '总量',
        data: [150, 232, 201, 154, 190, 330, 410],
        itemStyle: {
          color: '#909399'
        }
      }
    ]
  }
  
  alertTrendChartInstance.value.setOption(option)
}

// 初始化告警类型分布图
const initAlertTypeChart = async () => {
  const echarts = await import('echarts')
  alertTypeChartInstance.value = echarts.init(alertTypeChart.value)
  
  const option = {
    tooltip: {
      trigger: 'item',
      formatter: '{a} <br/>{b}: {c} ({d}%)'
    },
    legend: {
      orient: 'vertical',
      left: 10,
      data: ['恶意软件', '异常流量', '端口扫描', '暴力破解', 'Web攻击', '其他']
    },
    series: [
      {
        name: '告警类型',
        type: 'pie',
        radius: ['50%', '70%'],
        avoidLabelOverlap: false,
        itemStyle: {
          borderRadius: 10,
          borderColor: '#fff',
          borderWidth: 2
        },
        label: {
          show: false,
          position: 'center'
        },
        emphasis: {
          label: {
            show: true,
            fontSize: '18',
            fontWeight: 'bold'
          }
        },
        labelLine: {
          show: false
        },
        data: [
          { value: 335, name: '恶意软件' },
          { value: 310, name: '异常流量' },
          { value: 234, name: '端口扫描' },
          { value: 135, name: '暴力破解' },
          { value: 154, name: 'Web攻击' },
          { value: 104, name: '其他' }
        ]
      }
    ]
  }
  
  alertTypeChartInstance.value.setOption(option)
}

// 处理窗口大小变化
const handleResize = () => {
  if (alertTrendChartInstance.value) {
    alertTrendChartInstance.value.resize()
  }
  if (alertTypeChartInstance.value) {
    alertTypeChartInstance.value.resize()
  }
}

// 获取告警类型对应的标签类型
const getAlertTypeTag = (type) => {
  const typeMap = {
    '恶意软件': 'danger',
    'Web攻击': 'danger',
    '暴力破解': 'warning',
    '端口扫描': 'warning',
    '异常流量': 'info'
  }
  return typeMap[type] || 'info'
}

// 获取严重程度对应的标签类型
const getSeverityTag = (severity) => {
  const severityMap = {
    '高': 'danger',
    '中': 'warning',
    '低': 'info'
  }
  return severityMap[severity] || 'info'
}

// 查看所有告警
const viewAllAlerts = () => {
  router.push('/alerts')
}

// 查看告警详情
const viewAlertDetail = (id) => {
  router.push(`/alerts/detail/${id}`)
}
// 在 script setup 中添加
let refreshTimer = null

// 设置定时刷新（每30秒刷新一次）
const startAutoRefresh = () => {
  refreshTimer = setInterval(() => {
    loadDashboardData()
    loadAlertTrendData()
    loadAlertTypeData()
  }, 30000) // 30秒
}

// 停止定时刷新
const stopAutoRefresh = () => {
  if (refreshTimer) {
    clearInterval(refreshTimer)
    refreshTimer = null
  }
}

</script>

<style scoped>
.dashboard-container {
  padding: 24px;
  min-height: 100vh;
}

/* 页面头部 */
.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 32px;
  padding: 24px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 12px;
  color: white;
  box-shadow: 0 8px 32px rgba(102, 126, 234, 0.3);
}

.header-content {
  flex: 1;
}

.page-title {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 0 0 8px 0;
  font-size: 28px;
  font-weight: 600;
}

.title-icon {
  font-size: 32px;
}

.page-subtitle {
  margin: 0;
  font-size: 16px;
  opacity: 0.9;
  font-weight: 400;
}

/* 统计卡片区域 */
.stats-section {
  margin-bottom: 32px;
}

.section-title {
  display: flex;
  align-items: baseline;
  gap: 12px;
  margin-bottom: 20px;
}

.section-title h2 {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: #2c3e50;
}

.section-subtitle {
  font-size: 14px;
  color: #7f8c8d;
}

.stats-cards {
  margin-bottom: 0;
}

.stat-card {
  position: relative;
  padding: 24px;
  background: white;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  transition: all 0.3s ease;
  overflow: hidden;
  cursor: pointer;
}

.stat-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 30px rgba(0, 0, 0, 0.12);
}

.stat-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 4px;
  background: linear-gradient(90deg, #3498db, #2ecc71);
}

.stat-card-danger::before {
  background: linear-gradient(90deg, #e74c3c, #c0392b);
}

.stat-card-success::before {
  background: linear-gradient(90deg, #2ecc71, #27ae60);
}

.stat-card-primary::before {
  background: linear-gradient(90deg, #3498db, #2980b9);
}

.stat-card-info::before {
  background: linear-gradient(90deg, #95a5a6, #7f8c8d);
}

.stat-card-content {
  position: relative;
  z-index: 2;
}

.stat-value {
  font-size: 32px;
  font-weight: 700;
  color: #2c3e50;
  margin-bottom: 8px;
  line-height: 1;
}

.stat-title {
  font-size: 14px;
  color: #7f8c8d;
  margin-bottom: 12px;
  font-weight: 500;
}

.stat-trend {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  font-weight: 600;
}

.trend-icon {
  font-size: 14px;
}

.trend-up {
  color: #27ae60;
}

.trend-down {
  color: #e74c3c;
}

.trend-text {
  font-weight: 600;
}

.stat-icon {
  position: absolute;
  top: 20px;
  right: 20px;
  font-size: 40px;
  opacity: 0.1;
  z-index: 1;
}

/* 图表区域 */
.charts-section {
  margin-bottom: 32px;
}

.chart-card {
  background: white;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  overflow: hidden;
  height: 420px;
  display: flex;
  flex-direction: column;
}

.card-header {
  padding: 24px;
  border-bottom: 1px solid #f0f0f0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #fafafa;
}

.header-left {
  flex: 1;
}

.card-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 4px 0;
  font-size: 16px;
  font-weight: 600;
  color: #2c3e50;
}

.card-subtitle {
  font-size: 12px;
  color: #7f8c8d;
  margin: 0;
}

.time-range-selector {
  margin-left: auto;
}

.chart-container {
  flex: 1;
  padding: 16px;
}

/* 告警列表区域 */
.alerts-section {
  background: white;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  overflow: hidden;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 24px;
  background: #fafafa;
  border-bottom: 1px solid #f0f0f0;
}

.section-header .section-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: #2c3e50;
}

.alerts-table-wrapper {
  padding: 0;
}

.alerts-table {
  border-radius: 0;
}

.alerts-table .el-table__header {
  background: #fafafa;
}

.alerts-table .el-table__row:hover {
  background: #f8f9fa;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .dashboard-container {
    padding: 16px;
  }
  
  .page-header {
    flex-direction: column;
    gap: 16px;
    text-align: center;
  }
  
  .chart-card {
    height: 360px;
  }
}

@media (max-width: 768px) {
  .stats-cards .el-col {
    margin-bottom: 16px;
  }
  
  .page-title {
    font-size: 24px;
  }
  
  .chart-card {
    height: 300px;
  }
}
</style>