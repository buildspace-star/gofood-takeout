import Vue from 'vue'
import Vuex from 'vuex'

Vue.use(Vuex)

export default new Vuex.Store({
  state: {
    token: localStorage.getItem('token') || '',
    cartList: [],
    shopStatus: 1,
    addressData: null,
    remarkData: '',
    deliveryFee: 5,
    gender: 0
  },
  mutations: {
    setToken(state, token) {
      state.token = token
      localStorage.setItem('token', token)
    },
    setCartList(state, list) {
      state.cartList = list
    },
    addToCart(state, item) {
      const existing = state.cartList.find(
        c => c.dishId === item.dishId && c.setmealId === item.setmealId && c.dishFlavor === item.dishFlavor
      )
      if (existing) {
        existing.number++
      } else {
        state.cartList.push({ ...item, number: 1 })
      }
    },
    subFromCart(state, item) {
      const idx = state.cartList.findIndex(
        c => c.dishId === item.dishId && c.setmealId === item.setmealId && c.dishFlavor === item.dishFlavor
      )
      if (idx !== -1) {
        if (state.cartList[idx].number > 1) {
          state.cartList[idx].number--
        } else {
          state.cartList.splice(idx, 1)
        }
      }
    },
    clearCart(state) {
      state.cartList = []
    },
    setShopStatus(state, status) {
      state.shopStatus = status
    },
    setAddress(state, data) {
      state.addressData = data
    },
    setRemark(state, data) {
      state.remarkData = data
    },
    setDeliveryFee(state, fee) {
      state.deliveryFee = fee
    },
    setGender(state, gender) {
      state.gender = gender
    }
  },
  getters: {
    cartTotal(state) {
      return state.cartList.reduce((sum, item) => sum + item.number, 0)
    },
    cartAmount(state) {
      return state.cartList.reduce((sum, item) => sum + item.amount * item.number, 0)
    }
  }
})
