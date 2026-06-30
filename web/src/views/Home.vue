<template>
  <div class="home">
    <div class="header">
      <h2>GoFood 外卖</h2>
      <span class="shop-status" :class="shopStatus === 1 ? 'open' : 'closed'">
        {{ shopStatus === 1 ? '营业中' : '已打烊' }}
      </span>
    </div>

    <div class="category-tabs">
      <div
        v-for="cat in categories"
        :key="cat.id"
        class="tab-item"
        :class="{ active: activeCategory === cat.id }"
        @click="activeCategory = cat.id"
      >{{ cat.name }}</div>
    </div>

    <div class="dish-list">
      <div v-for="item in filteredItems" :key="`${item.itemType}-${item.id}`" class="dish-card">
        <img :src="item.image" :alt="item.name" class="dish-img" @error="handleImgError" />
        <div class="dish-info">
          <div class="dish-name">
            {{ item.name }}
            <span v-if="item.itemType === 'setmeal'" class="dish-tag">套餐</span>
          </div>
          <div class="dish-desc">{{ item.description }}</div>
          <div class="dish-bottom">
            <span class="dish-price">¥{{ item.price }}</span>
            <div class="dish-actions">
              <button v-if="getCartNumber(item) > 0" class="btn-sub" @click="subItemFromList(item)">-</button>
              <span v-if="getCartNumber(item) > 0" class="cart-num">{{ getCartNumber(item) }}</span>
              <button class="btn-add" @click="addItemFromList(item)">+</button>
            </div>
          </div>
        </div>
      </div>
      <div v-if="filteredItems.length === 0" class="empty">暂无内容</div>
    </div>

    <div v-if="cartTotal > 0" class="cart-bar">
      <div class="cart-info" @click="showCart = !showCart">
        <div class="cart-icon">
          <i class="el-icon-shopping-cart-2" />
          <span class="cart-badge">{{ cartTotal }}</span>
        </div>
        <span class="cart-amount">¥{{ cartAmount.toFixed(2) }}</span>
      </div>
      <button class="btn-submit" @click="goCheckout">去结算</button>
    </div>

    <div v-if="showCart && cartList.length > 0" class="cart-popup">
      <div class="cart-header">
        <span>购物车</span>
        <span class="clear-btn" @click="clearCart">清空</span>
      </div>
      <div v-for="item in cartList" :key="item.id || item.dishId" class="cart-item">
        <span class="cart-item-name">{{ item.name }}</span>
        <span class="cart-item-price">¥{{ (item.amount * item.number).toFixed(2) }}</span>
        <div class="cart-item-actions">
          <button class="btn-sub" @click="subItem(item)">-</button>
          <span>{{ item.number }}</span>
          <button class="btn-add" @click="addItem(item)">+</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { getCategoryList, getDishList, getSetmealList, getShopStatus, addCart, subCart, getCartList, cleanCart } from '../api'

export default {
  name: 'Home',
  data() {
    return {
      shopStatus: 1,
      categories: [],
      activeCategory: null,
      dishMap: {},
      cartList: [],
      showCart: false
    }
  },
  computed: {
    filteredItems() {
      return this.dishMap[this.activeCategory] || []
    },
    cartTotal() {
      return this.cartList.reduce((s, i) => s + i.number, 0)
    },
    cartAmount() {
      return this.cartList.reduce((s, i) => s + i.amount * i.number, 0)
    }
  },
  async created() {
    await this.loadShopStatus()
    await this.loadCategories()
    await this.loadCart()
  },
  methods: {
    async loadShopStatus() {
      try {
        const res = await getShopStatus()
        this.shopStatus = parseInt(res.data) || 1
      } catch (e) { /* ignore */ }
    },
    async loadCategories() {
      try {
        const [dishCategoryRes, setmealCategoryRes] = await Promise.all([
          getCategoryList(1),
          getCategoryList(2)
        ])
        this.categories = [
          ...((dishCategoryRes.data || []).map(cat => ({ ...cat, itemType: 'dish' }))),
          ...((setmealCategoryRes.data || []).map(cat => ({ ...cat, itemType: 'setmeal' })))
        ]
        if (this.categories.length > 0) {
          this.activeCategory = this.categories[0].id
          for (const cat of this.categories) {
            if (cat.itemType === 'setmeal') {
              const setmealRes = await getSetmealList(cat.id)
              this.$set(
                this.dishMap,
                cat.id,
                (setmealRes.data || []).map(item => ({ ...item, itemType: 'setmeal' }))
              )
            } else {
              const dishRes = await getDishList(cat.id)
              this.$set(
                this.dishMap,
                cat.id,
                (dishRes.data || []).map(item => ({ ...item, itemType: 'dish' }))
              )
            }
          }
        }
      } catch (e) { /* ignore */ }
    },
    async loadCart() {
      try {
        const res = await getCartList()
        this.cartList = res.data || []
      } catch (e) { /* ignore */ }
    },
    getCartNumber(item) {
      const cartItem = this.cartList.find(c => {
        if (item.itemType === 'setmeal') {
          return c.setmealId === item.id
        }
        return c.dishId === item.id
      })
      return cartItem ? cartItem.number : 0
    },
    async addItemFromList(item) {
      try {
        if (item.itemType === 'setmeal') {
          await addCart({ setmealId: item.id, dishFlavor: null })
        } else {
          await addCart({ dishId: item.id, dishFlavor: null })
        }
        await this.loadCart()
      } catch (e) { /* ignore */ }
    },
    async subItemFromList(item) {
      try {
        if (item.itemType === 'setmeal') {
          await subCart({ setmealId: item.id, dishFlavor: null })
        } else {
          await subCart({ dishId: item.id, dishFlavor: null })
        }
        await this.loadCart()
      } catch (e) { /* ignore */ }
    },
    async addItem(item) {
      try {
        await addCart({ dishId: item.dishId, setmealId: item.setmealId, dishFlavor: item.dishFlavor })
        await this.loadCart()
      } catch (e) { /* ignore */ }
    },
    async subItem(item) {
      try {
        await subCart({ dishId: item.dishId, setmealId: item.setmealId, dishFlavor: item.dishFlavor })
        await this.loadCart()
      } catch (e) { /* ignore */ }
    },
    async clearCart() {
      try {
        await cleanCart()
        this.cartList = []
        this.showCart = false
      } catch (e) { /* ignore */ }
    },
    goCheckout() {
      this.$router.push('/checkout')
    },
    handleImgError(e) {
      e.target.src = 'data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" width="80" height="80"><rect fill="%23f0f0f0" width="80" height="80"/><text x="50%25" y="50%25" fill="%23ccc" font-size="12" text-anchor="middle" dy=".3em">暂无图</text></svg>'
    }
  }
}
</script>

<style scoped lang="scss">
.home { padding-bottom: 110px; }
.header {
  background: linear-gradient(135deg, #ffc200, #ff9900);
  padding: 20px 16px 16px;
  color: #fff;
  display: flex;
  justify-content: space-between;
  align-items: center;
  h2 { font-size: 20px; }
}
.shop-status {
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 10px;
  &.open { background: rgba(255,255,255,0.3); }
  &.closed { background: rgba(0,0,0,0.2); }
}
.category-tabs {
  display: flex;
  overflow-x: auto;
  background: #fff;
  padding: 8px 0;
  white-space: nowrap;
  border-bottom: 1px solid #f0f0f0;
  .tab-item {
    padding: 6px 16px;
    font-size: 14px;
    color: #666;
    cursor: pointer;
    &.active { color: #ffc200; font-weight: bold; border-bottom: 2px solid #ffc200; }
  }
}
.dish-list { padding: 8px; }
.dish-card {
  display: flex;
  background: #fff;
  border-radius: 8px;
  margin-bottom: 8px;
  overflow: hidden;
}
.dish-img {
  width: 100px;
  height: 100px;
  object-fit: cover;
  flex-shrink: 0;
}
.dish-info {
  flex: 1;
  padding: 8px 12px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}
.dish-name { font-size: 15px; font-weight: bold; color: #333; }
.dish-desc { font-size: 12px; color: #999; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.dish-bottom { display: flex; justify-content: space-between; align-items: center; }
.dish-price { color: #ff5b3d; font-size: 16px; font-weight: bold; }
.dish-actions { display: flex; align-items: center; gap: 6px; }
.btn-add, .btn-sub {
  width: 24px; height: 24px; border-radius: 50%; border: none;
  display: flex; align-items: center; justify-content: center;
  font-size: 16px; cursor: pointer;
}
.btn-add { background: #ffc200; color: #fff; }
.btn-sub { background: #f0f0f0; color: #666; }
.cart-num { font-size: 14px; min-width: 16px; text-align: center; }
.empty { text-align: center; padding: 40px; color: #999; }
.cart-bar {
  position: fixed;
  bottom: 50px;
  left: 50%;
  transform: translateX(-50%);
  width: 100%;
  max-width: 480px;
  height: 50px;
  background: #333;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 12px;
  z-index: 998;
}
.cart-info { display: flex; align-items: center; gap: 12px; cursor: pointer; }
.cart-icon {
  position: relative;
  i { font-size: 24px; color: #ffc200; }
}
.cart-badge {
  position: absolute;
  top: -6px;
  right: -8px;
  background: #ff5b3d;
  color: #fff;
  font-size: 10px;
  min-width: 16px;
  height: 16px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
}
.cart-amount { color: #fff; font-size: 16px; font-weight: bold; }
.btn-submit {
  background: #ffc200;
  border: none;
  color: #333;
  padding: 8px 20px;
  border-radius: 20px;
  font-size: 14px;
  font-weight: bold;
  cursor: pointer;
}
.cart-popup {
  position: fixed;
  bottom: 100px;
  left: 50%;
  transform: translateX(-50%);
  width: 100%;
  max-width: 480px;
  background: #fff;
  border-radius: 8px 8px 0 0;
  max-height: 300px;
  overflow-y: auto;
  z-index: 997;
  box-shadow: 0 -2px 10px rgba(0,0,0,0.1);
}
.cart-header {
  display: flex;
  justify-content: space-between;
  padding: 12px 16px;
  border-bottom: 1px solid #f0f0f0;
  font-weight: bold;
}
.clear-btn { color: #999; font-size: 13px; cursor: pointer; }
.cart-item {
  display: flex;
  align-items: center;
  padding: 10px 16px;
  border-bottom: 1px solid #f5f5f5;
}
.cart-item-name { flex: 1; font-size: 14px; }
.cart-item-price { color: #ff5b3d; margin-right: 12px; font-size: 14px; }
.cart-item-actions { display: flex; align-items: center; gap: 6px; }
</style>
