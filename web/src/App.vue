<template>
  <div id="app">
    <router-view />
    <tab-bar v-if="showTabBar" />
  </div>
</template>

<script>
import TabBar from './components/TabBar.vue'

export default {
  name: 'App',
  components: { TabBar },
  computed: {
    showTabBar() {
      const path = this.$route.path
      return path === '/' || path === '/my' || path === '/orders'
    }
  }
}
</script>

<style>
#app {
  height: 100%;
  background: #f5f5f5;
}
</style>
