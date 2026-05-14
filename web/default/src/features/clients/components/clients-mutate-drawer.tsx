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
import { createClient, updateClient, getClient } from '../api'
import { CLIENT_STATUS, ERROR_MESSAGES, SUCCESS_MESSAGES } from '../constants'
import { type Client, type ClientFormData } from '../types'
import { useClients } from './clients-provider'

// ============================================================================
// Form Schema
// ============================================================================

const clientFormSchema = z.object({
  software_id: z.string().min(1, 'Software ID is required'),
  company_name: z.string().optional(),
  business_license: z.string().optional(),
  admin_name: z.string().optional(),
  phone: z.string().optional(),
  status: z.string(),
  activation_code: z.string().optional(),
})

type ClientFormValues = z.infer<typeof clientFormSchema>

const CLIENT_FORM_DEFAULT_VALUES: ClientFormValues = {
  software_id: '',
  company_name: '',
  business_license: '',
  admin_name: '',
  phone: '',
  status: CLIENT_STATUS.ENABLED,
  activation_code: '',
}

function transformClientToFormDefaults(client: Client): ClientFormValues {
  return {
    software_id: client.software_id,
    company_name: client.company_name || '',
    business_license: client.business_license || '',
    admin_name: client.admin_name || '',
    phone: client.phone || '',
    status: client.status || CLIENT_STATUS.ENABLED,
    activation_code: client.activation_code || '',
  }
}

function transformFormToPayload(data: ClientFormValues): ClientFormData {
  return {
    software_id: data.software_id,
    company_name: data.company_name || '',
    business_license: data.business_license || '',
    admin_name: data.admin_name || '',
    phone: data.phone || '',
    status: data.status,
    activation_code: data.activation_code || undefined,
  }
}

// ============================================================================
// Component
// ============================================================================

type ClientsMutateDrawerProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  currentRow?: Client
}

export function ClientsMutateDrawer({
  open,
  onOpenChange,
  currentRow,
}: ClientsMutateDrawerProps) {
  const { t } = useTranslation()
  const isUpdate = !!currentRow
  const { triggerRefresh } = useClients()
  const [isSubmitting, setIsSubmitting] = useState(false)

  const form = useForm<ClientFormValues>({
    resolver: zodResolver(clientFormSchema),
    defaultValues: CLIENT_FORM_DEFAULT_VALUES,
  })

  useEffect(() => {
    if (open && isUpdate && currentRow) {
      getClient(currentRow.id).then((result) => {
        if (result.success && result.data) {
          form.reset(transformClientToFormDefaults(result.data))
        }
      })
    } else if (open && !isUpdate) {
      form.reset(CLIENT_FORM_DEFAULT_VALUES)
    }
  }, [open, isUpdate, currentRow, form])

  const onSubmit = async (data: ClientFormValues) => {
    setIsSubmitting(true)
    try {
      const payload = transformFormToPayload(data)
      const result = isUpdate
        ? await updateClient(currentRow!.id, payload)
        : await createClient(payload)

      if (result.success) {
        toast.success(
          isUpdate
            ? t(SUCCESS_MESSAGES.CLIENT_UPDATED)
            : t(SUCCESS_MESSAGES.CLIENT_CREATED)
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
            {isUpdate ? t('Update') : t('Create')} {t('Client')}
          </SheetTitle>
          <SheetDescription>
            {isUpdate
              ? t('Update the client by providing necessary info.')
              : t('Add a new client by providing necessary info.')}
          </SheetDescription>
        </SheetHeader>
        <Form {...form}>
          <form
            id='client-form'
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
                name='software_id'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('Software ID')}</FormLabel>
                    <FormControl>
                      <Input
                        {...field}
                        placeholder={t('Enter software ID')}
                        disabled={isUpdate}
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
                        <SelectItem value={CLIENT_STATUS.ENABLED}>
                          {t('Enabled')}
                        </SelectItem>
                        <SelectItem value={CLIENT_STATUS.DISABLED}>
                          {t('Disabled')}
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
          <Button form='client-form' type='submit' disabled={isSubmitting}>
            {isSubmitting ? t('Saving...') : t('Save changes')}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
