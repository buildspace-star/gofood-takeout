import request from '../utils/request'

export const getCategoryList = (type) => request.get('/user/category/list', { params: { type } })

export const getDishList = (categoryId) => request.get('/user/dish/list', { params: { categoryId } })

export const getSetmealList = (categoryId) => request.get('/user/setmeal/list', { params: { categoryId } })

export const getSetmealDish = (id) => request.get(`/user/setmeal/dish/${id}`)

export const addCart = (data) => request.post('/user/shoppingCart/add', data)

export const subCart = (data) => request.post('/user/shoppingCart/sub', data)

export const getCartList = () => request.get('/user/shoppingCart/list')

export const cleanCart = () => request.delete('/user/shoppingCart/clean')

export const submitOrder = (data) => request.post('/user/order/submit', data)

export const getOrderList = (params) => request.get('/user/order/historyOrders', { params })

export const getOrderDetail = (id) => request.get(`/user/order/orderDetail/${id}`)

export const cancelOrder = (id) => request.put(`/user/order/cancel/${id}`)

export const repetitionOrder = (id) => request.post(`/user/order/repetition/${id}`)

export const reminderOrder = (id) => request.get(`/user/order/reminder/${id}`)

export const getAddressList = () => request.get('/user/addressBook/list')

export const getAddressDefault = () => request.get('/user/addressBook/default')

export const getAddressById = (id) => request.get(`/user/addressBook/${id}`)

export const addAddress = (data) => request.post('/user/addressBook', data)

export const updateAddress = (data, id) => request.put('/user/addressBook', data, { params: { id } })

export const deleteAddress = (id) => request.delete('/user/addressBook', { params: { id } })

export const setDefaultAddress = (id) => request.put('/user/addressBook/default', { id })

export const getShopStatus = () => request.get('/user/shop/status')

export const sendLoginCode = (email) => request.post('/user/user/sendCode', { email })

export const userLogin = (email, code) => request.post('/user/user/login', { email, code })
