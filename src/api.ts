export interface AssetFormData {
  patrimonio: string
  nome: string
  department_id: string
  estado: string
}

export interface AssetItem extends AssetFormData {
  id: string
  setor: string
  created_at?: string
  updated_at?: string
}

export interface DepartmentFormData {
  nome: string
  codigo: string
  responsavel: string
}

export interface DepartmentItem extends DepartmentFormData {
  id: string
  created_at?: string
  updated_at?: string
}

interface LoginResponse {
  authenticated: boolean
}

interface ApiError {
  error?: string
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const response = await fetch(path, {
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
      ...options.headers,
    },
    ...options,
  })

  if (!response.ok) {
    let message = 'Nao foi possivel concluir a operacao.'
    try {
      const payload = (await response.json()) as ApiError
      if (payload.error) message = payload.error
    } catch {
      // Keep the generic fallback when the server cannot return JSON.
    }
    throw new Error(message)
  }

  if (response.status === 204) {
    return undefined as T
  }

  return (await response.json()) as T
}

export function login(password: string) {
  return request<LoginResponse>('/api/login', {
    method: 'POST',
    body: JSON.stringify({ password }),
  })
}

export function fetchDepartments() {
  return request<DepartmentItem[]>('/api/departments')
}

export function createDepartment(department: DepartmentFormData) {
  return request<DepartmentItem>('/api/departments', {
    method: 'POST',
    body: JSON.stringify(department),
  })
}

export function updateDepartment(id: string, department: DepartmentFormData) {
  return request<DepartmentItem>(`/api/departments/${id}`, {
    method: 'PUT',
    body: JSON.stringify(department),
  })
}

export function deleteDepartment(id: string) {
  return request<void>(`/api/departments/${id}`, {
    method: 'DELETE',
  })
}

export function fetchAssets() {
  return request<AssetItem[]>('/api/assets')
}

export function createAsset(asset: AssetFormData) {
  return request<AssetItem>('/api/assets', {
    method: 'POST',
    body: JSON.stringify(asset),
  })
}

export function updateAsset(id: string, asset: AssetFormData) {
  return request<AssetItem>(`/api/assets/${id}`, {
    method: 'PUT',
    body: JSON.stringify(asset),
  })
}

export function deleteAsset(id: string) {
  return request<void>(`/api/assets/${id}`, {
    method: 'DELETE',
  })
}
