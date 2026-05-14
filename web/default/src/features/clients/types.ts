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
// Client Schema & Types
// ============================================================================

export const clientSchema = z.object({
  id: z.number(),
  software_id: z.string(),
  company_name: z.string(),
  business_license: z.string(),
  admin_name: z.string(),
  phone: z.string(),
  status: z.string(),
  activation_code: z.string(),
  created_time: z.number(),
  DeletedAt: z.any().nullable().optional(),
})
export type Client = z.infer<typeof clientSchema>

export const clientListSchema = z.array(clientSchema)

// ============================================================================
// API Request/Response Types
// ============================================================================

export interface ApiResponse<T = unknown> {
  success: boolean
  message?: string
  data?: T
}

export interface GetClientsParams {
  p?: number
  page_size?: number
}

export interface GetClientsResponse {
  success: boolean
  message?: string
  data?: {
    items: Client[]
    total: number
    page: number
    page_size: number
  }
}

export interface SearchClientsParams {
  keyword?: string
  software_id?: string
  company_name?: string
  activation_code?: string
  p?: number
  page_size?: number
}

export interface ClientFormData {
  software_id: string
  company_name: string
  business_license: string
  admin_name: string
  phone: string
  status: string
  activation_code?: string
}

// ============================================================================
// Dialog Types
// ============================================================================

export type ClientsDialogType = 'create' | 'update' | 'delete'
