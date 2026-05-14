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
  Device,
  GetDevicesParams,
  GetDevicesResponse,
  SearchDevicesParams,
  DeviceFormData,
  ApiResponse,
} from './types'

// ============================================================================
// Device Management APIs
// ============================================================================

/**
 * Get paginated devices list
 */
export async function getDevices(
  params: GetDevicesParams = {}
): Promise<GetDevicesResponse> {
  const { p = 1, page_size = 10 } = params
  const res = await api.get(`/admin/devices?p=${p}&page_size=${page_size}`)
  return res.data
}

/**
 * Search devices by name, device_id, company_name, or activation_code
 */
export async function searchDevices(
  params: SearchDevicesParams
): Promise<GetDevicesResponse> {
  const { name = '', device_id = '', company_name = '', activation_code = '', p = 1, page_size = 10 } = params
  const query = new URLSearchParams()
  if (name) query.set('name', name)
  if (device_id) query.set('device_id', device_id)
  if (company_name) query.set('company_name', company_name)
  if (activation_code) query.set('activation_code', activation_code)
  query.set('p', String(p))
  query.set('page_size', String(page_size))
  const res = await api.get(`/admin/devices/search?${query.toString()}`)
  return res.data
}

/**
 * Get single device by ID
 */
export async function getDevice(id: number): Promise<ApiResponse<Device>> {
  const res = await api.get(`/admin/devices/${id}`)
  return res.data
}

/**
 * Create a new device
 */
export async function createDevice(
  data: DeviceFormData
): Promise<ApiResponse<Device>> {
  const res = await api.post('/admin/devices', data)
  return res.data
}

/**
 * Update an existing device
 */
export async function updateDevice(
  id: number,
  data: DeviceFormData
): Promise<ApiResponse<Partial<Device>>> {
  const res = await api.put(`/admin/devices/${id}`, data)
  return res.data
}

/**
 * Delete a device (soft delete)
 */
export async function deleteDevice(id: number): Promise<ApiResponse> {
  const res = await api.delete(`/admin/devices/${id}`)
  return res.data
}
