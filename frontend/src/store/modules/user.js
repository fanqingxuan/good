import { getToken, setToken, removeToken } from '@/utils/auth'

const USER_INFO_KEY = 'userInfo'

function getUserInfo() {
  try {
    const userInfo = localStorage.getItem(USER_INFO_KEY)
    return userInfo ? JSON.parse(userInfo) : null
  } catch (e) {
    return null
  }
}

function setUserInfo(userInfo) {
  localStorage.setItem(USER_INFO_KEY, JSON.stringify(userInfo))
}

function removeUserInfo() {
  localStorage.removeItem(USER_INFO_KEY)
}

const state = {
  token: getToken(),
  userInfo: getUserInfo()
}

const mutations = {
  SET_TOKEN: (state, token) => {
    state.token = token
  },
  SET_USER_INFO: (state, userInfo) => {
    state.userInfo = userInfo
    if (userInfo) {
      setUserInfo(userInfo)
    } else {
      removeUserInfo()
    }
  }
}

const actions = {
  logout({ commit }) {
    return new Promise((resolve) => {
      removeToken()
      removeUserInfo()
      commit('SET_TOKEN', '')
      commit('SET_USER_INFO', null)
      resolve()
    })
  }
}

export default {
  namespaced: true,
  state,
  mutations,
  actions
}
