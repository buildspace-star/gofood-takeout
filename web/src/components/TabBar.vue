<template>
  <div class="tab-bar">
    <div
      v-for="tab in tabs"
      :key="tab.path"
      class="tab-item"
      :class="{ active: currentPath === tab.path }"
      @click="$router.push(tab.path)"
    >
      <i :class="tab.icon" />
      <span>{{ tab.label }}</span>
    </div>
  </div>
</template>

<script>
export default {
  name: 'TabBar',
  data() {
    return {
      tabs: [
        { path: '/', label: '首页', icon: 'el-icon-food' },
        { path: '/orders', label: '订单', icon: 'el-icon-document' },
        { path: '/my', label: '我的', icon: 'el-icon-user' }
      ]
    }
  },
  computed: {
    currentPath() {
      return this.$route.path
    }
  }
}
</script>

<style scoped lang="scss">
.tab-bar {
  position: fixed;
  bottom: 0;
  left: 50%;
  transform: translateX(-50%);
  width: 100%;
  max-width: 480px;
  height: 50px;
  background: #fff;
  display: flex;
  border-top: 1px solid #eee;
  z-index: 999;
}
.tab-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  color: #999;
  cursor: pointer;
  i { font-size: 20px; margin-bottom: 2px; }
  &.active { color: #ffc200; }
}
</style>
