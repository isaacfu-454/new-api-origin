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
import { useTranslation } from 'react-i18next'
import { SectionPageLayout } from '@/components/layout'
import { DevicesDeleteDialog } from './components/devices-delete-dialog'
import { DevicesMutateDrawer } from './components/devices-mutate-drawer'
import { DevicesPrimaryButtons } from './components/devices-primary-buttons'
import { DevicesProvider, useDevices } from './components/devices-provider'
import { DevicesTable } from './components/devices-table'

function DevicesContent() {
  const { t } = useTranslation()
  const { open, setOpen, currentRow } = useDevices()

  return (
    <>
      <SectionPageLayout>
        <SectionPageLayout.Title>{t('Devices')}</SectionPageLayout.Title>
        <SectionPageLayout.Description>
          {t('Manage devices and their activation')}
        </SectionPageLayout.Description>
        <SectionPageLayout.Actions>
          <DevicesPrimaryButtons />
        </SectionPageLayout.Actions>
        <SectionPageLayout.Content>
          <DevicesTable />
        </SectionPageLayout.Content>
      </SectionPageLayout>

      <DevicesMutateDrawer
        open={open === 'create' || open === 'update'}
        onOpenChange={(isOpen) => !isOpen && setOpen(null)}
        currentRow={open === 'update' ? currentRow || undefined : undefined}
      />
      <DevicesDeleteDialog />
    </>
  )
}

export function Devices() {
  return (
    <DevicesProvider>
      <DevicesContent />
    </DevicesProvider>
  )
}
