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
import { type ColumnDef } from '@tanstack/react-table'
import { useTranslation } from 'react-i18next'
import { formatTimestamp } from '@/lib/format'
import { Checkbox } from '@/components/ui/checkbox'
import { DataTableColumnHeader } from '@/components/data-table'
import { LongText } from '@/components/long-text'
import { StatusBadge } from '@/components/status-badge'
import { CLIENT_STATUSES, isClientDeleted } from '../constants'
import { type Client } from '../types'
import { DataTableRowActions } from './data-table-row-actions'

export function useClientsColumns(): ColumnDef<Client>[] {
  const { t } = useTranslation()
  return [
    {
      id: 'select',
      header: ({ table }) => (
        <Checkbox
          checked={table.getIsAllPageRowsSelected()}
          indeterminate={table.getIsSomePageRowsSelected()}
          onCheckedChange={(value) => table.toggleAllPageRowsSelected(!!value)}
          aria-label='Select all'
          className='translate-y-[2px]'
        />
      ),
      cell: ({ row }) => (
        <Checkbox
          checked={row.getIsSelected()}
          onCheckedChange={(value) => row.toggleSelected(!!value)}
          aria-label='Select row'
          className='translate-y-[2px]'
        />
      ),
      enableSorting: false,
      enableHiding: false,
      meta: { label: t('Select') },
    },
    {
      accessorKey: 'id',
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title='ID' />
      ),
      cell: ({ row }) => {
        return <div className='w-[60px]'>{row.getValue('id')}</div>
      },
      meta: { label: t('ID'), mobileHidden: true },
    },
    {
      accessorKey: 'software_id',
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title={t('Software ID')} />
      ),
      cell: ({ row }) => {
        const softwareId = row.getValue('software_id') as string
        const companyName = row.original.company_name

        return (
          <div className='flex min-w-[160px] flex-col gap-1'>
            <LongText className='max-w-[180px] font-medium'>{softwareId}</LongText>
            {companyName && (
              <LongText className='text-muted-foreground max-w-[180px] text-xs'>
                {companyName}
              </LongText>
            )}
          </div>
        )
      },
      enableHiding: false,
      meta: { label: t('Software ID'), mobileTitle: true },
    },
    {
      accessorKey: 'company_name',
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title={t('Company')} />
      ),
      cell: ({ row }) => {
        const company = row.getValue('company_name') as string
        return (
          <LongText className='max-w-[160px]'>
            {company || '-'}
          </LongText>
        )
      },
      meta: { label: t('Company') },
    },
    {
      accessorKey: 'status',
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title={t('Status')} />
      ),
      cell: ({ row }) => {
        const client = row.original

        if (isClientDeleted(client)) {
          return (
            <StatusBadge
              label={t('Deleted')}
              variant='danger'
              showDot={false}
              copyable={false}
            />
          )
        }

        const statusConfig =
          CLIENT_STATUSES[client.status as keyof typeof CLIENT_STATUSES]

        if (!statusConfig) {
          return (
            <StatusBadge
              label={client.status || '-'}
              variant='neutral'
              copyable={false}
            />
          )
        }

        return (
          <StatusBadge
            label={t(statusConfig.labelKey)}
            variant={statusConfig.variant}
            showDot={statusConfig.showDot}
            copyable={false}
          />
        )
      },
      filterFn: (row, id, value) => {
        return value.includes(String(row.getValue(id)))
      },
      enableSorting: false,
      meta: { label: t('Status'), mobileBadge: true },
    },
    {
      accessorKey: 'admin_name',
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title={t('Admin Name')} />
      ),
      cell: ({ row }) => {
        const adminName = row.getValue('admin_name') as string
        return (
          <span className='text-sm'>
            {adminName || '-'}
          </span>
        )
      },
      meta: { label: t('Admin Name') },
    },
    {
      accessorKey: 'phone',
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title={t('Phone')} />
      ),
      cell: ({ row }) => {
        const phone = row.getValue('phone') as string
        return (
          <span className='text-sm text-muted-foreground'>
            {phone || '-'}
          </span>
        )
      },
      meta: { label: t('Phone'), mobileHidden: true },
    },
    {
      accessorKey: 'activation_code',
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title={t('Activation Code')} />
      ),
      cell: ({ row }) => {
        const code = row.getValue('activation_code') as string
        return (
          <span className='text-sm font-mono text-muted-foreground'>
            {code || '-'}
          </span>
        )
      },
      meta: { label: t('Activation Code'), mobileHidden: true },
    },
    {
      accessorKey: 'created_time',
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title={t('Created At')} />
      ),
      cell: ({ row }) => {
        const ts = row.getValue('created_time') as number | undefined
        return (
          <span className='text-muted-foreground text-sm'>
            {ts ? formatTimestamp(ts) : '-'}
          </span>
        )
      },
      meta: { label: t('Created At'), mobileHidden: true },
    },
    {
      id: 'actions',
      cell: ({ row }) => <DataTableRowActions row={row} />,
      meta: { label: t('Actions') },
    },
  ]
}
