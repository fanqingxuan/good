import request from '@/utils/request'

// 获取设备类型列表（含关联产品）
export function getDeviceTypeList() {
  return request({
    url: '/calculator/device-type/list',
    method: 'get'
  })
}

// 添加设备产品映射
export function addDeviceProduct(data) {
  return request({
    url: '/calculator/device-product/add',
    method: 'post',
    data
  })
}

// 删除设备产品映射
export function deleteDeviceProduct(data) {
  return request({
    url: '/calculator/device-product/delete',
    method: 'post',
    data
  })
}

// 设置默认产品
export function setDefaultProduct(data) {
  return request({
    url: '/calculator/device-product/set-default',
    method: 'post',
    data
  })
}
