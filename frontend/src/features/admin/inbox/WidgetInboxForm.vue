<template>
  <form @submit="onSubmit" class="space-y-6 w-full">
    <!-- Basic Fields -->
    <FormField v-slot="{ componentField }" name="name">
      <FormItem>
        <FormLabel>{{ $t('globals.terms.name') }}</FormLabel>
        <FormControl>
          <Input type="text" placeholder="Support Widget" v-bind="componentField" />
        </FormControl>
        <FormDescription>
          {{ $t('admin.inbox.name.description') }}
        </FormDescription>
        <FormMessage />
      </FormItem>
    </FormField>

    <!-- Webhook Secret -->
    <FormField v-slot="{ componentField }" name="webhook_secret">
      <FormItem>
        <FormLabel>{{ $t('admin.inbox.widget.webhookSecret') }}</FormLabel>
        <FormControl>
          <div class="flex gap-2">
            <Input
              type="text"
              placeholder="Generate a secure secret key"
              v-bind="componentField"
              class="flex-1"
            />
            <Button
              type="button"
              variant="outline"
              @click="generateSecret"
              :disabled="isGenerating"
            >
              <RefreshCw :class="['w-4 h-4', isGenerating && 'animate-spin']" />
              {{ $t('globals.terms.generate') }}
            </Button>
          </div>
        </FormControl>
        <FormDescription>
          {{ $t('admin.inbox.widget.webhookSecretDescription') }}
        </FormDescription>
        <FormMessage />
      </FormItem>
    </FormField>

    <!-- Webhook URL Info -->
    <div class="box p-4 bg-blue-50 dark:bg-blue-950/20 border-blue-200 dark:border-blue-800">
      <div class="flex items-start space-x-3">
        <Info class="w-5 h-5 text-blue-600 flex-shrink-0 mt-0.5" />
        <div class="flex-1 space-y-2">
          <p class="font-semibold text-blue-900 dark:text-blue-100">
            {{ $t('admin.inbox.widget.webhookUrlTitle') }}
          </p>
          <p class="text-sm text-blue-700 dark:text-blue-300">
            {{ $t('admin.inbox.widget.webhookUrlDescription') }}
          </p>
          <code class="block mt-2 p-2 bg-blue-100 dark:bg-blue-900 rounded text-sm font-mono">
            {{ webhookUrl }}
          </code>
          <Button
            type="button"
            variant="outline"
            size="sm"
            @click="copyWebhookUrl"
            class="mt-2"
          >
            <Copy class="w-4 h-4 mr-1" />
            {{ $t('globals.terms.copy') }}
          </Button>
        </div>
      </div>
    </div>

    <!-- Enabled Toggle -->
    <FormField v-slot="{ componentField, handleChange }" name="enabled">
      <FormItem class="flex flex-row items-center justify-between box p-4">
        <div class="space-y-0.5">
          <FormLabel class="text-base">{{ $t('globals.terms.enabled') }}</FormLabel>
          <FormDescription>{{ $t('admin.inbox.enabled.description') }}</FormDescription>
        </div>
        <FormControl>
          <Switch :checked="componentField.modelValue" @update:checked="handleChange" />
        </FormControl>
      </FormItem>
    </FormField>

    <!-- CSAT Toggle -->
    <FormField v-slot="{ componentField, handleChange }" name="csat_enabled">
      <FormItem class="flex flex-row items-center justify-between box p-4">
        <div class="space-y-0.5">
          <FormLabel class="text-base">{{ $t('admin.inbox.csatSurveys') }}</FormLabel>
          <FormDescription>
            {{ $t('admin.inbox.csatSurveys.description_1') }}
          </FormDescription>
        </div>
        <FormControl>
          <Switch :checked="componentField.modelValue" @update:checked="handleChange" />
        </FormControl>
      </FormItem>
      <p class="!mt-2 text-muted-foreground text-sm">
        {{ $t('admin.inbox.csatSurveys.description_2') }}
      </p>
    </FormField>

    <!-- Documentation Link -->
    <div class="box p-4 border-dashed">
      <div class="flex items-start space-x-3">
        <BookOpen class="w-5 h-5 text-muted-foreground flex-shrink-0 mt-0.5" />
        <div class="flex-1">
          <p class="font-semibold mb-1">{{ $t('admin.inbox.widget.documentationTitle') }}</p>
          <p class="text-sm text-muted-foreground mb-2">
            {{ $t('admin.inbox.widget.documentationDescription') }}
          </p>
          <Button
            type="button"
            variant="outline"
            size="sm"
            @click="openDocumentation"
          >
            <ExternalLink class="w-4 h-4 mr-1" />
            {{ $t('globals.terms.viewDocumentation') }}
          </Button>
        </div>
      </div>
    </div>

    <!-- Submit Button -->
    <div class="flex justify-end space-x-2 pt-4">
      <Button type="button" variant="outline" @click="$emit('cancel')" :disabled="isLoading">
        {{ $t('globals.messages.cancel') }}
      </Button>
      <Button type="submit" :disabled="isLoading">
        <Loader2 v-if="isLoading" class="w-4 h-4 mr-2 animate-spin" />
        {{ submitLabel }}
      </Button>
    </div>
  </form>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useForm } from 'vee-validate'
import { toTypedSchema } from '@vee-validate/zod'
import * as z from 'zod'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage
} from '@/components/ui/form'
import { RefreshCw, Info, Copy, BookOpen, ExternalLink, Loader2 } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import { useEmitter } from '@/composables/useEmitter'
import { EMITTER_EVENTS } from '@/constants/emitterEvents'

const props = defineProps({
  initialValues: {
    type: Object,
    default: () => ({})
  },
  submitForm: {
    type: Function,
    required: true
  },
  submitLabel: {
    type: String,
    default: null
  },
  isLoading: {
    type: Boolean,
    default: false
  },
  inboxId: {
    type: Number,
    default: null
  }
})

const emit = defineEmits(['cancel'])

const { t } = useI18n()
const emitter = useEmitter()
const isGenerating = ref(false)
const copied = ref(false)

const widgetFormSchema = (t) => z.object({
  name: z.string().min(1, t('globals.messages.required')),
  webhook_secret: z.string().min(16, t('admin.inbox.widget.secretMinLength')),
  enabled: z.boolean().optional(),
  csat_enabled: z.boolean().optional()
})

const form = useForm({
  validationSchema: computed(() => toTypedSchema(widgetFormSchema(t))),
  initialValues: {
    name: props.initialValues.name || '',
    webhook_secret: props.initialValues.webhook_secret || '',
    enabled: props.initialValues.enabled !== undefined ? props.initialValues.enabled : true,
    csat_enabled: props.initialValues.csat_enabled !== undefined ? props.initialValues.csat_enabled : false
  }
})

const submitLabel = computed(() => {
  return props.submitLabel || t('globals.messages.save')
})

const webhookUrl = computed(() => {
  const baseUrl = window.location.origin
  const inboxId = props.inboxId || '{inbox_id}'
  return `${baseUrl}/api/v1/widget/webhook/${inboxId}`
})

const generateSecret = async () => {
  isGenerating.value = true
  try {
    // Generate a random 32-character hex string
    const array = new Uint8Array(16)
    crypto.getRandomValues(array)
    const secret = Array.from(array, byte => byte.toString(16).padStart(2, '0')).join('')
    form.setFieldValue('webhook_secret', secret)
  } catch (error) {
    console.error('Error generating secret:', error)
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
      variant: 'destructive',
      description: t('globals.messages.error')
    })
  } finally {
    isGenerating.value = false
  }
}

const copyWebhookUrl = async () => {
  try {
    await navigator.clipboard.writeText(webhookUrl.value)
    copied.value = true
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
      description: t('globals.messages.copiedToClipboard')
    })
    setTimeout(() => {
      copied.value = false
    }, 2000)
  } catch (error) {
    console.error('Error copying:', error)
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
      variant: 'destructive',
      description: t('globals.messages.error')
    })
  }
}

const openDocumentation = () => {
  window.open('https://docs.harbordesk.io/configuration/widget-inbox', '_blank')
}

const onSubmit = form.handleSubmit(async (values) => {
  await props.submitForm(values)
})
</script>
