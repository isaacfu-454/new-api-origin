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
import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Sheet,
  SheetClose,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { createDevice, updateDevice, getDevice } from '../api'
import { DEVICE_STATUS, ERROR_MESSAGES, SUCCESS_MESSAGES } from '../constants'
import { type Device, type DeviceFormData } from '../types'
import { useDevices } from './devices-provider'

// ============================================================================
// Form Schema
// ============================================================================

const deviceFormSchema = z.object({
  name: z.string().optional(),
  device_id: z.string().min(1, 'Device ID is required'),
  status: z.string(),
  company_name: z.string().optional(),
  business_license: z.string().optional(),
  admin_name: z.string().optional(),
  phone: z.string().optional(),
  activation_code: z.string().optional(),
})

type DeviceFormValues = z.infer<typeof deviceFormSchema>

const DEVICE_FORM_DEFAULT_VALUES: DeviceFormValues = {
  name: '',
  device_id: '',
  status: DEVICE_STATUS.INACTIVE,
  company_name: '',
  business_license: '',
  admin_name: '',
  phone: '',
  activation_code: '',
}

function transformDeviceToFormDefaults(device: Device): DeviceFormValues {
  return {
    name: device.name || '',
    device_id: device.device_id,
    status: device.status || DEVICE_STATUS.INACTIVE,
    company_name: device.company_name || '',
    business_license: device.business_license || '',
    admin_name: device.admin_name || '',
    phone: device.phone || '',
    activation_code: device.activation_code || '',
  }
}

function transformFormToPayload(data: DeviceFormValues): DeviceFormData {
  return {
    name: data.name || '',
    device_id: data.device_id,
    status: data.status,
    company_name: data.company_name || '',
    business_license: data.business_license || '',
    admin_name: data.admin_name || '',
    phone: data.phone || '',
    activation_code: data.activation_code || undefined,
  }
}

// ============================================================================
// Component
// ============================================================================

type DevicesMutateDrawerProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  currentRow?: Device
}

export function DevicesMutateDrawer({
  open,
  onOpenChange,
  currentRow,
}: DevicesMutateDrawerProps) {
  const { t } = useTranslation()
  const isUpdate = !!currentRow
  const { triggerRefresh } = useDevices()
  const [isSubmitting, setIsSubmitting] = useState(false)

  const form = useForm<DeviceFormValues>({
    resolver: zodResolver(deviceFormSchema),
    defaultValues: DEVICE_FORM_DEFAULT_VALUES,
  })

  useEffect(() => {
    if (open && isUpdate && currentRow) {
      getDevice(currentRow.id).then((result) => {
        if (result.success && result.data) {
          form.reset(transformDeviceToFormDefaults(result.data))
        }
      })
    } else if (open && !isUpdate) {
      form.reset(DEVICE_FORM_DEFAULT_VALUES)
    }
  }, [open, isUpdate, currentRow, form])

  const onSubmit = async (data: DeviceFormValues) => {
    setIsSubmitting(true)
    try {
      const payload = transformFormToPayload(data)
      const result = isUpdate
        ? await updateDevice(currentRow!.id, payload)
        : await createDevice(payload)

      if (result.success) {
        toast.success(
          isUpdate
            ? t(SUCCESS_MESSAGES.DEVICE_UPDATED)
            : t(SUCCESS_MESSAGES.DEVICE_CREATED)
        )
        onOpenChange(false)
        triggerRefresh()
      } else {
        toast.error(
          result.message ||
            (isUpdate
              ? t(ERROR_MESSAGES.UPDATE_FAILED)
              : t(ERROR_MESSAGES.CREATE_FAILED))
        )
      }
    } catch (_error) {
      toast.error(t(ERROR_MESSAGES.UNEXPECTED))
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <Sheet
      open={open}
      onOpenChange={(v) => {
        onOpenChange(v)
        if (!v) {
          form.reset()
        }
      }}
    >
      <SheetContent className='flex h-dvh w-full flex-col gap-0 overflow-hidden p-0 sm:max-w-[600px]'>
        <SheetHeader className='border-b px-4 py-3 text-start sm:px-6 sm:py-4'>
          <SheetTitle>
            {isUpdate ? t('Update') : t('Create')} {t('Device')}
          </SheetTitle>
          <SheetDescription>
            {isUpdate
              ? t('Update the device by providing necessary info.')
              : t('Add a new device by providing necessary info.')}
          </SheetDescription>
        </SheetHeader>
        <Form {...form}>
          <form
            id='device-form'
            onSubmit={form.handleSubmit(onSubmit)}
            className='flex-1 space-y-4 overflow-y-auto px-3 py-3 pb-4 sm:space-y-6 sm:px-4'
          >
            {/* Basic Information */}
            <div className='space-y-4'>
              <h3 className='text-sm font-medium'>
                {t('Basic Information')}
              </h3>

              <FormField
                control={form.control}
                name='device_id'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('Device ID')}</FormLabel>
                    <FormControl>
                      <Input
                        {...field}
                        placeholder={t('Enter device ID')}
                        disabled={isUpdate}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name='name'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('Name')}</FormLabel>
                    <FormControl>
                      <Input
                        {...field}
                        placeholder={t('Enter device name')}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name='status'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('Status')}</FormLabel>
                    <Select
                      onValueChange={field.onChange}
                      value={field.value}
                    >
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder={t('Select status')} />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value={DEVICE_STATUS.ACTIVE}>
                          {t('Active')}
                        </SelectItem>
                        <SelectItem value={DEVICE_STATUS.INACTIVE}>
                          {t('Inactive')}
                        </SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            {/* Company Information */}
            <div className='space-y-4'>
              <h3 className='text-sm font-medium'>
                {t('Company Information')}
              </h3>

              <FormField
                control={form.control}
                name='company_name'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('Company Name')}</FormLabel>
                    <FormControl>
                      <Input
                        {...field}
                        placeholder={t('Enter company name')}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name='business_license'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('Business License')}</FormLabel>
                    <FormControl>
                      <Input
                        {...field}
                        placeholder={t('Enter business license')}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            {/* Contact Information */}
            <div className='space-y-4'>
              <h3 className='text-sm font-medium'>
                {t('Contact Information')}
              </h3>

              <FormField
                control={form.control}
                name='admin_name'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('Admin Name')}</FormLabel>
                    <FormControl>
                      <Input
                        {...field}
                        placeholder={t('Enter admin name')}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name='phone'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('Phone')}</FormLabel>
                    <FormControl>
                      <Input
                        {...field}
                        placeholder={t('Enter phone number')}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            {/* Activation Code */}
            {isUpdate && (
              <div className='space-y-4'>
                <h3 className='text-sm font-medium'>
                  {t('Activation')}
                </h3>

                <FormField
                  control={form.control}
                  name='activation_code'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Activation Code')}</FormLabel>
                      <FormControl>
                        <Input
                          {...field}
                          placeholder={t('Activation code (read-only)')}
                          disabled
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
            )}
          </form>
        </Form>
        <SheetFooter className='grid grid-cols-2 gap-2 border-t px-4 py-3 sm:flex sm:px-6 sm:py-4'>
          <SheetClose render={<Button variant='outline' />}>
            {t('Close')}
          </SheetClose>
          <Button form='device-form' type='submit' disabled={isSubmitting}>
            {isSubmitting ? t('Saving...') : t('Save changes')}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
