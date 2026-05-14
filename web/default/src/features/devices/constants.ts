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
import type { Device } from './types'

// ============================================================================
// Device Utilities
// ============================================================================

export const isDeviceDeleted = (device: Device): boolean => {
  return device.DeletedAt != null
}

// ============================================================================
// Device Status Configuration
// ============================================================================

export const DEVICE_STATUS = {
  ACTIVE: 'active',
  INACTIVE: 'inactive',
} as const

export const DEVICE_STATUSES = {
  [DEVICE_STATUS.ACTIVE]: {
    labelKey: 'Active',
    variant: 'success' as const,
    showDot: true,
  },
  [DEVICE_STATUS.INACTIVE]: {
    labelKey: 'Inactive',
    variant: 'neutral' as const,
    showDot: true,
  },
} as const

export const getDeviceStatusOptions = (t: (key: string) => string) => [
  { label: t('Active'), value: DEVICE_STATUS.ACTIVE },
  { label: t('Inactive'), value: DEVICE_STATUS.INACTIVE },
]

// ============================================================================
// Error Messages
// ============================================================================

export const ERROR_MESSAGES = {
  UNEXPECTED: 'An unexpected error occurred',
  NO_DEVICE: 'No device selected',
  LOAD_FAILED: 'Failed to load devices',
  SEARCH_FAILED: 'Failed to search devices',
  CREATE_FAILED: 'Failed to create device',
  UPDATE_FAILED: 'Failed to update device',
  DELETE_FAILED: 'Failed to delete device',
} as const

// ============================================================================
// Success Messages
// ============================================================================

export const SUCCESS_MESSAGES = {
  DEVICE_CREATED: 'Device created successfully',
  DEVICE_UPDATED: 'Device updated successfully',
  DEVICE_DELETED: 'Device deleted successfully',
} as const
