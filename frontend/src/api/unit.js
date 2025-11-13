import request from '@/utils/request'

export function getUnitList(params) {
  return request({
    url: '/unit/list',
    method: 'get',
    params
  })
}
