/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { api } from '@/lib/api'
import type {
  Client,
  GetClientsParams,
  GetClientsResponse,
  SearchClientsParams,
  ClientFormData,
  ApiResponse,
} from './types'

/**
 * Get paginated clients list
 */
export async function getClients(
  params: GetClientsParams = {}
): Promise<GetClientsResponse> {
  const { p = 1, page_size = 10 } = params
  const res = await api.get(`/admin/clients?p=${p}&page_size=${page_size}`)
  return res.data
}

/**
 * Search clients by software_id, company_name, or activation_code
 */
export async function searchClients(
  params: SearchClientsParams
): Promise<GetClientsResponse> {
  const { software_id = '', company_name = '', activation_code = '', p = 1, page_size = 10 } = params
  const query = new URLSearchParams()
  if (software_id) query.set('software_id', software_id)
  if (company_name) query.set('company_name', company_name)
  if (activation_code) query.set('activation_code', activation_code)
  query.set('p', String(p))
  query.set('page_size', String(page_size))
  const res = await api.get(`/admin/clients/search?${query.toString()}`)
  return res.data
}

/**
 * Get single client by ID
 */
export async function getClient(id: number): Promise<ApiResponse<Client>> {
  const res = await api.get(`/admin/clients/${id}`)
  return res.data
}

/**
 * Create a new client
 */
export async function createClient(
  data: ClientFormData
): Promise<ApiResponse<Client>> {
  const res = await api.post('/admin/clients', data)
  return res.data
}

/**
 * Update an existing client
 */
export async function updateClient(
  id: number,
  data: ClientFormData
): Promise<ApiResponse<Partial<Client>>> {
  const res = await api.put(`/admin/clients/${id}`, data)
  return res.data
}

/**
 * Delete a client (soft delete)
 */
export async function deleteClient(id: number): Promise<ApiResponse> {
  const res = await api.delete(`/admin/clients/${id}`)
  return res.data
}
