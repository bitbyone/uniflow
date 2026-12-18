// A small hash router: #/tasks/12 → { page: 'tasks', id: '12' }.
export const route = $state({ page: 'tasks', id: '' })

function read() {
  const [page, id] = location.hash.replace(/^#\/?/, '').split('/')
  route.page = page || 'tasks'
  route.id = id ?? ''
}

window.addEventListener('hashchange', read)
read()
