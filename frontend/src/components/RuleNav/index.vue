<template>
  <div class="rule-nav-container">
    <div class="rule-nav">
      <el-card 
        class="nav-card" 
        :class="{ active: activeNav === 'rules' }"
        @click="navigateTo('/rules')"
      >
        <div class="nav-icon">
          <i class="el-icon-files"></i>
        </div>
        <div class="nav-title">规则管理</div>
      </el-card>
      
      <el-card 
        class="nav-card" 
        :class="{ active: activeNav === 'daily' }"
        @click="navigateTo('/rules/daily')"
      >
        <div class="nav-icon">
          <i class="el-icon-date"></i>
        </div>
        <div class="nav-title">每日新增规则</div>
      </el-card>
      
      <el-card 
        class="nav-card" 
        :class="{ active: activeNav === 'categories' }"
        @click="navigateTo('/rules/categories')"
      >
        <div class="nav-icon">
          <i class="el-icon-tree"></i>
        </div>
        <div class="nav-title">规则分类</div>
      </el-card>
    </div>
  </div>
</template>

<script>
export default {
  name: 'RuleNav',
  props: {
    // 当前激活的导航项
    active: {
      type: String,
      default: 'rules'
    }
  },
  computed: {
    activeNav() {
      return this.active;
    }
  },
  methods: {
    navigateTo(path) {
      if (this.$route.path !== path) {
        this.$router.push(path);
      }
    }
  }
}
</script>

<style scoped>
.rule-nav-container {
  margin-bottom: 20px;
}

.rule-nav {
  display: flex;
  gap: 15px;
}

.nav-card {
  width: 180px;
  height: 80px;
  cursor: pointer;
  transition: all 0.3s;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
}

.nav-card:hover {
  transform: translateY(-3px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.nav-card.active {
  background-color: #ecf5ff;
  border-color: #409EFF;
}

.nav-icon {
  font-size: 24px;
  margin-bottom: 8px;
  color: #409EFF;
}

.nav-title {
  font-size: 16px;
  font-weight: bold;
}
</style>