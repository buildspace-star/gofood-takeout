<template>
  <div class="checkout-page">
    <div class="page-header">
      <i class="el-icon-arrow-left" @click="$router.back()" />
      <span>提交订单</span>
    </div>

    <div class="section">
      <div class="section-title">收货地址</div>
      <div v-if="defaultAddress" class="address-card" @click="$router.push('/address')">
        <div class="address-info">
          <span class="address-name">{{ defaultAddress.consignee }}</span>
          <span class="address-phone">{{ defaultAddress.phone }}</span>
        </div>
        <div class="address-detail">{{ defaultAddress.detail }}</div>
      </div>
      <div v-else class="no-address" @click="$router.push('/address/edit')">
        <i class="el-icon-plus" /> 添加收货地址
      </div>
    </div>

    <div class="section">
      <div class="section-title">订单明细</div>
      <div v-for="item in cartList" :key="item.id || item.dishId" class="cart-item">
        <span class="item-name">{{ item.name }}</span>
        <span class="item-num">x{{ item.number }}</span>
        <span class="item-price">¥{{ (item.amount * item.number).toFixed(2) }}</span>
      </div>
    </div>

    <div class="section remark-section">
      <div class="section-title">备注</div>
      <el-input v-model="remark" type="textarea" :rows="2" placeholder="请输入备注" />
    </div>

    <div class="bottom-bar">
      <div class="total">
        <span>合计：</span>
        <span class="total-amount">¥{{ totalAmount.toFixed(2) }}</span>
      </div>
      <button class="btn-submit" @click="submitOrder">提交订单</button>
    </div>
  </div>
</template>

<script>
import { getCartList, getAddressDefault, getAddressList, submitOrder } from '../api'

export default {
  name: 'Checkout',
  data() {
    return {
      cartList: [],
      defaultAddress: null,
      remark: ''
    }
  },
  computed: {
    totalAmount() {
      return this.cartList.reduce((s, i) => s + i.amount * i.number, 0)
    }
  },
  async created() {
    await this.loadCart()
    await this.loadAddress()
  },
  methods: {
    async loadCart() {
      try {
        const res = await getCartList()
        this.cartList = res.data || []
      } catch (e) { /* ignore */ }
    },
    async loadAddress() {
      try {
        const res = await getAddressDefault()
        this.defaultAddress = res.data
      } catch (e) {
        try {
          const res2 = await getAddressList()
          const list = res2.data || []
          if (list.length > 0) this.defaultAddress = list[0]
        } catch (e2) { /* ignore */ }
      }
    },
    async submitOrder() {
      if (!this.defaultAddress) {
        this.$message.warning('请先添加收货地址')
        return
      }
      if (this.cartList.length === 0) {
        this.$message.warning('购物车为空')
        return
      }
      try {
        const res = await submitOrder({
          addressBookId: this.defaultAddress.id,
          payMethod: 1,
          remark: this.remark
        })
        this.$message.success('下单成功')
        this.$router.push('/success')
      } catch (e) { /* ignore */ }
    }
  }
}
</script>

<style scoped lang="scss">
.checkout-page { min-height: 100vh; background: #f5f5f5; padding-bottom: 70px; }
.page-header {
  background: #fff; padding: 12px 16px; display: flex; align-items: center; gap: 12px;
  border-bottom: 1px solid #f0f0f0; position: sticky; top: 0; z-index: 10;
  i { font-size: 20px; cursor: pointer; }
  span { font-size: 17px; font-weight: bold; }
}
.section { background: #fff; margin: 8px 12px; border-radius: 8px; padding: 12px; }
.section-title { font-size: 15px; font-weight: bold; margin-bottom: 8px; color: #333; }
.address-card { cursor: pointer; }
.address-info { margin-bottom: 4px; }
.address-name { font-weight: bold; margin-right: 12px; }
.address-phone { color: #666; }
.address-detail { font-size: 14px; color: #666; }
.no-address {
  padding: 16px; text-align: center; color: #ffc200; cursor: pointer;
  border: 1px dashed #ffc200; border-radius: 8px;
}
.cart-item {
  display: flex; align-items: center; padding: 8px 0;
  border-bottom: 1px solid #f5f5f5;
}
.item-name { flex: 1; font-size: 14px; }
.item-num { color: #999; margin: 0 12px; }
.item-price { color: #333; }
.remark-section { margin-bottom: 0; }
.bottom-bar {
  position: fixed; bottom: 0; left: 50%; transform: translateX(-50%);
  width: 100%; max-width: 480px; background: #fff; padding: 12px 16px;
  display: flex; justify-content: space-between; align-items: center;
  border-top: 1px solid #f0f0f0; z-index: 10;
}
.total-amount { color: #ff5b3d; font-size: 18px; font-weight: bold; }
.btn-submit {
  background: #ffc200; border: none; color: #333; padding: 10px 24px;
  border-radius: 20px; font-size: 15px; font-weight: bold; cursor: pointer;
}
</style>
