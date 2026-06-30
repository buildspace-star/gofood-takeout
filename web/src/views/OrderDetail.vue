<template>
  <div class="order-detail">
    <div class="page-header">
      <i class="el-icon-arrow-left" @click="$router.back()" />
      <span>订单详情</span>
    </div>

    <div v-if="order" class="detail-content">
      <div class="status-bar" :class="statusClass(order.status)">
        <span class="status-text">{{ statusText(order.status) }}</span>
      </div>

      <div class="section">
        <div class="section-title">订单信息</div>
        <div class="info-row"><span>订单号</span><span>{{ order.number }}</span></div>
        <div class="info-row"><span>下单时间</span><span>{{ order.orderTime }}</span></div>
        <div v-if="order.cancelReason" class="info-row"><span>取消原因</span><span>{{ order.cancelReason }}</span></div>
      </div>

      <div class="section">
        <div class="section-title">菜品信息</div>
        <div v-for="detail in order.orderDetailList" :key="detail.id" class="dish-item">
          <span class="dish-name">{{ detail.name }}</span>
          <span class="dish-num">x{{ detail.number }}</span>
          <span class="dish-price">¥{{ detail.amount }}</span>
        </div>
      </div>

      <div class="section total-bar">
        <span>合计</span>
        <span class="total-amount">¥{{ order.amount }}</span>
      </div>

      <div v-if="order.status === 1" class="action-bar">
        <button class="btn-cancel" @click="cancelOrder">取消订单</button>
      </div>
      <div v-if="order.status === 2 || order.status === 3" class="action-bar">
        <button class="btn-reminder" @click="reminder">催单</button>
      </div>
      <div v-if="order.status === 5" class="action-bar">
        <button class="btn-repetition" @click="repetition">再来一单</button>
      </div>
    </div>
  </div>
</template>

<script>
import { getOrderDetail, cancelOrder as cancelOrderApi, repetitionOrder as repetitionApi, reminderOrder as reminderApi } from '../api'

export default {
  name: 'OrderDetail',
  data() {
    return { order: null }
  },
  async created() {
    await this.loadOrder()
  },
  methods: {
    async loadOrder() {
      try {
        const res = await getOrderDetail(this.$route.params.id)
        this.order = res.data
      } catch (e) { /* ignore */ }
    },
    statusText(s) {
      const map = { 1: '待付款', 2: '待接单', 3: '已接单', 4: '派送中', 5: '已完成', 6: '已取消' }
      return map[s] || '未知'
    },
    statusClass(s) {
      if (s === 5) return 'completed'
      if (s === 6) return 'cancelled'
      return 'pending'
    },
    async cancelOrder() {
      try {
        await cancelOrderApi(this.order.id)
        this.$message.success('订单已取消')
        await this.loadOrder()
      } catch (e) { /* ignore */ }
    },
    async repetition() {
      try {
        await repetitionApi(this.order.id)
        this.$message.success('已加入购物车')
        this.$router.push('/')
      } catch (e) { /* ignore */ }
    },
    async reminder() {
      try {
        await reminderApi(this.order.id)
        this.$message.success('催单成功')
      } catch (e) { /* ignore */ }
    }
  }
}
</script>

<style scoped lang="scss">
.order-detail { min-height: 100vh; background: #f5f5f5; }
.page-header {
  background: #fff; padding: 12px 16px; display: flex; align-items: center; gap: 12px;
  border-bottom: 1px solid #f0f0f0; position: sticky; top: 0; z-index: 10;
  i { font-size: 20px; cursor: pointer; }
  span { font-size: 17px; font-weight: bold; }
}
.status-bar {
  padding: 20px 16px; color: #fff;
  &.pending { background: linear-gradient(135deg, #ffc200, #ff9900); }
  &.completed { background: linear-gradient(135deg, #67c23a, #5daf34); }
  &.cancelled { background: linear-gradient(135deg, #999, #666); }
}
.status-text { font-size: 20px; font-weight: bold; }
.section {
  background: #fff; margin: 8px 12px; border-radius: 8px; padding: 12px;
}
.section-title { font-size: 15px; font-weight: bold; margin-bottom: 8px; color: #333; }
.info-row {
  display: flex; justify-content: space-between; padding: 6px 0;
  font-size: 14px; color: #666;
}
.dish-item {
  display: flex; align-items: center; padding: 8px 0;
  border-bottom: 1px solid #f5f5f5;
}
.dish-name { flex: 1; font-size: 14px; }
.dish-num { color: #999; margin: 0 12px; }
.dish-price { color: #333; font-size: 14px; }
.total-bar {
  display: flex; justify-content: space-between; align-items: center;
  font-size: 16px; font-weight: bold;
}
.total-amount { color: #ff5b3d; font-size: 18px; }
.action-bar { padding: 16px; text-align: right; }
.btn-cancel, .btn-reminder, .btn-repetition {
  padding: 10px 24px; border-radius: 20px; border: none; font-size: 14px; cursor: pointer;
}
.btn-cancel { background: #fff; border: 1px solid #999; color: #666; }
.btn-reminder { background: #ffc200; color: #333; }
.btn-repetition { background: #ffc200; color: #333; font-weight: bold; }
</style>
