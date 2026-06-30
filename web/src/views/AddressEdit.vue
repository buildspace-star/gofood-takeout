<template>
  <div class="address-edit">
    <div class="page-header">
      <i class="el-icon-arrow-left" @click="$router.back()" />
      <span>{{ isEdit ? '编辑地址' : '新增地址' }}</span>
    </div>

    <div class="form-section">
      <div class="form-item">
        <label>收货人</label>
        <input v-model="form.consignee" placeholder="请输入收货人姓名" />
      </div>
      <div class="form-item">
        <label>性别</label>
        <div class="gender-group">
          <button
            type="button"
            class="gender-btn"
            :class="{ active: form.sex === '先生' }"
            @click="form.sex = '先生'"
          >先生</button>
          <button
            type="button"
            class="gender-btn"
            :class="{ active: form.sex === '女士' }"
            @click="form.sex = '女士'"
          >女士</button>
        </div>
      </div>
      <div class="form-item">
        <label>手机号</label>
        <input v-model="form.phone" placeholder="请输入手机号" type="tel" />
      </div>
      <div class="form-item">
        <label>详细地址</label>
        <input v-model="form.detail" placeholder="请输入详细地址" />
      </div>
      <div class="form-item">
        <label>设为默认地址</label>
        <el-switch v-model="form.isDefault" :active-value="1" :inactive-value="0" />
      </div>
    </div>

    <button class="btn-save" @click="save">保存</button>
  </div>
</template>

<script>
import { addAddress, updateAddress, getAddressById } from '../api'

export default {
  name: 'AddressEdit',
  data() {
    return {
      form: {
        consignee: '',
        sex: '先生',
        phone: '',
        detail: '',
        isDefault: 0
      }
    }
  },
  computed: {
    isEdit() { return !!this.$route.params.id }
  },
  async created() {
    if (this.isEdit) {
      try {
        const res = await getAddressById(this.$route.params.id)
        this.form = {
          ...this.form,
          ...(res.data || {}),
          sex: (res.data && res.data.sex) || this.form.sex
        }
      } catch (e) { /* ignore */ }
    }
  },
  methods: {
    async save() {
      if (!this.form.consignee) { this.$message.warning('请输入收货人'); return }
      if (!this.form.sex) { this.$message.warning('请选择性别'); return }
      if (!this.form.phone) { this.$message.warning('请输入手机号'); return }
      if (!this.form.detail) { this.$message.warning('请输入详细地址'); return }
      try {
        if (this.isEdit) {
          await updateAddress(this.form, this.$route.params.id)
        } else {
          await addAddress(this.form)
        }
        this.$message.success('保存成功')
        this.$router.back()
      } catch (e) { /* ignore */ }
    }
  }
}
</script>

<style scoped lang="scss">
.address-edit { min-height: 100vh; background: #f5f5f5; }
.page-header {
  background: #fff; padding: 12px 16px; display: flex; align-items: center; gap: 12px;
  border-bottom: 1px solid #f0f0f0; position: sticky; top: 0; z-index: 10;
  i { font-size: 20px; cursor: pointer; }
  span { font-size: 17px; font-weight: bold; }
}
.form-section { background: #fff; margin: 12px; border-radius: 8px; overflow: hidden; }
.form-item {
  display: flex; align-items: center; padding: 14px 16px;
  border-bottom: 1px solid #f5f5f5;
  label { width: 80px; font-size: 15px; color: #333; flex-shrink: 0; }
  input { flex: 1; border: none; outline: none; font-size: 15px; }
}
.gender-group {
  display: flex;
  gap: 10px;
}
.gender-btn {
  border: 1px solid #e5e5e5;
  background: #fff;
  color: #666;
  border-radius: 16px;
  padding: 6px 14px;
  font-size: 14px;
}
.gender-btn.active {
  border-color: #ffc200;
  background: #fff7d6;
  color: #333;
}
.btn-save {
  display: block; width: calc(100% - 24px); margin: 24px auto;
  padding: 14px; background: #ffc200; border: none; border-radius: 24px;
  font-size: 16px; font-weight: bold; color: #333; cursor: pointer;
}
</style>
