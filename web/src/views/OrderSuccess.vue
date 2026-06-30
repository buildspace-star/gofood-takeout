<template>
  <div class="success-page">
    <div class="success-icon">
      <i class="el-icon-circle-check" />
    </div>
    <h2>下单成功</h2>
    <p>您的订单已提交，请耐心等待</p>
    <div class="actions">
      <button class="btn-order" @click="$router.push('/orders')">查看订单</button>
      <button class="btn-home" @click="$router.push('/')">返回首页</button>
    </div>
  </div>
</template>

<script>
export default { name: 'OrderSuccess' }
</script>

<style scoped lang="scss">
.success-page {
  min-height: 100vh; display: flex; flex-direction: column;
  align-items: center; justify-content: center; background: #fff;
}
.success-icon i { font-size: 64px; color: #67c23a; }
h2 { margin: 16px 0 8px; color: #333; }
p { color: #999; font-size: 14px; }
.actions { margin-top: 32px; display: flex; gap: 16px; }
.btn-order, .btn-home {
  padding: 10px 24px; border-radius: 20px; font-size: 14px; cursor: pointer;
}
.btn-order { background: #ffc200; border: none; color: #333; font-weight: bold; }
.btn-home { background: #fff; border: 1px solid #ddd; color: #666; }
</style>
