<template>
  <div class="orders-page">
    <div class="page-header">
      <i class="el-icon-arrow-left" @click="$router.back()" />
      <span>历史订单</span>
    </div>

    <div v-if="orders.length === 0" class="empty">
      <i class="el-icon-document" />
      <p>暂无订单</p>
    </div>

    <div v-for="order in orders" :key="order.id" class="order-card" @click="$router.push(`/order/${order.id}`)">
      <div class="order-header">
        <span class="order-number">订单号: {{ order.number }}</span>
        <span class="order-status" :class="statusClass(order.status)">{{ statusText(order.status) }}</span>
      </div>
      <div v-for="detail in order.orderDetailList" :key="detail.id" class="order-dish">
        <span>{{ detail.name }}</span>
        <span>x{{ detail.number }}</span>
      </div>
      <div class="order-footer">
        <span>{{ order.orderTime }}</span>
        <span class="order-amount">¥{{ order.amount }}</span>
      </div>
    </div>

    <div v-if="hasMore" class="load-more" @click="loadMore">加载更多</div>
  </div>
</template>

<script>
import { getOrderList } from '../api'

export default {
  name: 'Orders',
  data() {
    return {
      orders: [],
      page: 1,
      hasMore: true
    }
  },
  created() {
    this.loadOrders()
  },
  methods: {
    async loadOrders() {
      try {
        const res = await getOrderList({ page: this.page, pageSize: 10 })
        const list = res.data && res.data.records ? res.data.records : []
        if (this.page === 1) {
          this.orders = list
        } else {
          this.orders = this.orders.concat(list)
        }
        this.hasMore = list.length >= 10
      } catch (e) { /* ignore */ }
    },
    loadMore() {
      this.page++
      this.loadOrders()
    },
    statusText(s) {
      const map = { 1: '待付款', 2: '待接单', 3: '已接单', 4: '派送中', 5: '已完成', 6: '已取消' }
      return map[s] || '未知'
    },
    statusClass(s) {
      if (s === 5) return 'completed'
      if (s === 6) return 'cancelled'
      return 'pending'
    }
  }
}
</script>

<style scoped lang="scss">
.orders-page { min-height: 100vh; background: #f5f5f5; padding-bottom: 60px; }
.page-header {
  background: #fff; padding: 12px 16px; display: flex; align-items: center; gap: 12px;
  border-bottom: 1px solid #f0f0f0; position: sticky; top: 0; z-index: 10;
  i { font-size: 20px; cursor: pointer; }
  span { font-size: 17px; font-weight: bold; }
}
.empty { text-align: center; padding: 60px 0; color: #999; i { font-size: 48px; } p { margin-top: 12px; } }
.order-card {
  background: #fff; margin: 8px 12px; border-radius: 8px; padding: 12px;
  cursor: pointer;
}
.order-header { display: flex; justify-content: space-between; margin-bottom: 8px; }
.order-number { font-size: 13px; color: #666; }
.order-status { font-size: 13px; font-weight: bold;
  &.pending { color: #ffc200; }
  &.completed { color: #67c23a; }
  &.cancelled { color: #999; }
}
.order-dish {
  display: flex; justify-content: space-between; padding: 4px 0;
  font-size: 14px; color: #333;
}
.order-footer {
  display: flex; justify-content: space-between; margin-top: 8px;
  padding-top: 8px; border-top: 1px solid #f5f5f5;
  font-size: 13px; color: #999;
}
.order-amount { color: #ff5b3d; font-weight: bold; font-size: 15px; }
.load-more { text-align: center; padding: 16px; color: #999; font-size: 14px; cursor: pointer; }
</style>
