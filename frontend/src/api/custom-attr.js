import request from '@/utils/request'

export function getCustomAttrList(params) {
  return request({
    url: '/custom-attr/list',
    method: 'get',
    params
  })
}

export function createCustomAttr(data) {
  return request({
    url: '/custom-attr/create',
    method: 'post',
    data
  })
}

export function updateCustomAttr(data) {
  return request({
    url: '/custom-attr/update',
    method: 'post',
    data
  })
}

export function deleteCustomAttr(data) {
  return request({
    url: '/custom-attr/delete',
    method: 'post',
    data
  })
}
