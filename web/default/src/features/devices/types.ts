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
import { z } from 'zod'

// ============================================================================
// Device Schema & Types
// ============================================================================

export const deviceSchema = z.object({
  id: z.number(),
  name: z.string(),
  device_id: z.string(),
  status: z.string(),
  company_name: z.string(),
  business_license: z.string(),
  admin_name: z.string(),
  phone: z.string(),
  activation_code: z.string(),
  created_time: z.number(),
  DeletedAt: z.any().nullable().optional(),
})
export type Device = z.infer<typeof deviceSchema>

export const deviceListSchema = z.array(deviceSchema)

// ============================================================================
// API Request/Response Types
// ============================================================================

export interface ApiResponse<T = unknown> {
  success: boolean
  message?: string
  data?: T
}

export interface GetDevicesParams {
  p?: number
  page_size?: number
}

export interface GetDevicesResponse {
  success: boolean
  message?: string
  data?: {
    items: Device[]
    total: number
    page: number
    page_size: number
  }
}

export interface SearchDevicesParams {
  keyword?: string
  name?: string
  device_id?: string
  company_name?: string
  activation_code?: string
  p?: number
  page_size?: number
}

export interface DeviceFormData {
  name: string
  device_id: string
  status: string
  company_name: string
  business_license: string
  admin_name: string
  phone: string
  activation_code?: string
}

// ============================================================================
// Dialog Types
// ============================================================================

export type DevicesDialogType = 'create' | 'update' | 'delete'
