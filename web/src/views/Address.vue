<template>
  <div class="address-page">
    <div class="page-header">
      <i class="el-icon-arrow-left" @click="$router.back()" />
      <span>地址管理</span>
    </div>

    <div v-if="addresses.length === 0" class="empty">
      <i class="el-icon-location" />
      <p>暂无收货地址</p>
    </div>

    <div v-for="addr in addresses" :key="addr.id" class="address-card">
      <div class="address-info">
        <div class="address-top">
          <span class="name">{{ addr.consignee }}</span>
          <span class="phone">{{ addr.phone }}</span>
          <span v-if="addr.isDefault === 1" class="default-tag">默认</span>
        </div>
        <div class="address-detail">{{ addr.detail }}</div>
      </div>
      <div class="address-actions">
        <span @click="editAddress(addr)"><i class="el-icon-edit" /></span>
        <span @click="deleteAddr(addr.id)"><i class="el-icon-delete" /></span>
        <span v-if="addr.isDefault !== 1" @click="setDefault(addr.id)"><i class="el-icon-star-off" /> 设为默认</span>
      </div>
    </div>

    <div class="add-btn" @click="$router.push('/address/edit')">
      <i class="el-icon-plus" /> 新增收货地址
    </div>
  </div>
</template>

<script>
import { getAddressList, deleteAddress, setDefaultAddress } from '../api'

export default {
  name: 'Address',
  data() { return { addresses: [] } },
  created() { this.loadAddresses() },
  methods: {
    async loadAddresses() {
      try {
        const res = await getAddressList()
        this.addresses = res.data || []
      } catch (e) { /* ignore */ }
    },
    editAddress(addr) {
      this.$router.push(`/address/edit/${addr.id}`)
    },
    async deleteAddr(id) {
      try {
        await this.$confirm('确定删除该地址？', '提示', { type: 'warning' })
        await deleteAddress(id)
        this.$message.success('已删除')
        this.loadAddresses()
      } catch (e) { /* ignore */ }
    },
    async setDefault(id) {
      try {
        await setDefaultAddress(id)
        this.$message.success('已设为默认')
        this.loadAddresses()
      } catch (e) { /* ignore */ }
    }
  }
}
</script>

<style scoped lang="scss">
.address-page { min-height: 100vh; background: #f5f5f5; padding-bottom: 80px; }
.page-header {
  background: #fff; padding: 12px 16px; display: flex; align-items: center; gap: 12px;
  border-bottom: 1px solid #f0f0f0; position: sticky; top: 0; z-index: 10;
  i { font-size: 20px; cursor: pointer; }
  span { font-size: 17px; font-weight: bold; }
}
.empty { text-align: center; padding: 60px 0; color: #999; i { font-size: 48px; } p { margin-top: 12px; } }
.address-card {
  background: #fff; margin: 8px 12px; border-radius: 8px; padding: 12px;
}
.address-top { display: flex; align-items: center; gap: 8px; margin-bottom: 4px; }
.name { font-weight: bold; font-size: 15px; }
.phone { color: #666; font-size: 14px; }
.default-tag {
  background: #ffc200; color: #333; font-size: 11px; padding: 1px 6px; border-radius: 4px;
}
.address-detail { font-size: 14px; color: #666; }
.address-actions {
  display: flex; gap: 16px; margin-top: 8px; padding-top: 8px;
  border-top: 1px solid #f5f5f5; font-size: 13px; color: #999;
  span { cursor: pointer; display: flex; align-items: center; gap: 4px; }
}
.add-btn {
  position: fixed; bottom: 0; left: 50%; transform: translateX(-50%);
  width: 100%; max-width: 480px; background: #ffc200; color: #333;
  text-align: center; padding: 14px; font-size: 16px; font-weight: bold;
  cursor: pointer; z-index: 10;
}
</style>
