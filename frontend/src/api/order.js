import request from '@/utils/request'

export function getOrderList(params) {
  return request({
    url: '/order/list',
    method: 'get',
    params
  })
}

export function getOrderDetail(params) {
  return request({
    url: '/order/detail',
    method: 'get',
    params
  })
}

export function createOrder(data) {
  return request({
    url: '/order/create',
    method: 'post',
    data
  })
}

export function updateOrder(data) {
  return request({
    url: '/order/update',
    method: 'post',
    data
  })
}

export function abandonOrder(data) {
  return request({
    url: '/order/abandon',
    method: 'post',
    data
  })
}

export function approveOrder(data) {
  return request({
    url: '/order/approve',
    method: 'post',
    data
  })
}
