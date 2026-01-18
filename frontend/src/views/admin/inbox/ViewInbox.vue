<template>
  <div class="mb-5">
    <CustomBreadcrumb :links="breadcrumbLinks" />
  </div>
  <Spinner v-if="isLoading" />
  <div v-else class="space-y-6">
    <!-- Basic Information -->
    <div class="box p-6 space-y-4">
      <h2 class="text-2xl font-bold mb-4">{{ $t('globals.terms.inbox') }} Details</h2>
      
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label class="text-sm font-semibold text-muted-foreground">{{ $t('globals.terms.name') }}</label>
          <p class="text-lg mt-1">{{ inbox.name || '-' }}</p>
        </div>
        
        <div>
          <label class="text-sm font-semibold text-muted-foreground">{{ $t('globals.terms.channel') }}</label>
          <p class="text-lg mt-1 capitalize">{{ inbox.channel || '-' }}</p>
        </div>
        
        <div>
          <label class="text-sm font-semibold text-muted-foreground">{{ $t('globals.terms.enabled') }}</label>
          <p class="text-lg mt-1">
            <Badge :variant="inbox.enabled ? 'default' : 'secondary'">
              {{ inbox.enabled ? $t('globals.terms.yes') : $t('globals.terms.no') }}
            </Badge>
          </p>
        </div>
        
        <div v-if="inbox.channel === 'email' && inbox.from">
          <label class="text-sm font-semibold text-muted-foreground">{{ $t('globals.terms.from') }}</label>
          <p class="text-lg mt-1">{{ inbox.from || '-' }}</p>
        </div>
        
        <div>
          <label class="text-sm font-semibold text-muted-foreground">{{ $t('admin.inbox.csatSurveys') }}</label>
          <p class="text-lg mt-1">
            <Badge :variant="inbox.csat_enabled ? 'default' : 'secondary'">
              {{ inbox.csat_enabled ? $t('globals.terms.yes') : $t('globals.terms.no') }}
            </Badge>
          </p>
        </div>
        
        <div>
          <label class="text-sm font-semibold text-muted-foreground">{{ $t('globals.terms.createdAt') }}</label>
          <p class="text-lg mt-1">{{ formatDate(inbox.created_at) }}</p>
        </div>
        
        <div>
          <label class="text-sm font-semibold text-muted-foreground">{{ $t('globals.terms.updatedAt') }}</label>
          <p class="text-lg mt-1">{{ formatDate(inbox.updated_at) }}</p>
        </div>
      </div>
    </div>

    <!-- Widget Inbox Details -->
    <div v-if="inbox.channel === 'widget'" class="box p-6 space-y-4">
      <h3 class="text-xl font-bold mb-4">{{ $t('globals.terms.widget') }} Configuration</h3>
      
      <!-- Webhook URL -->
      <div class="space-y-2">
        <label class="text-sm font-semibold text-muted-foreground">Webhook URL</label>
        <div class="flex gap-2">
          <code class="flex-1 p-3 bg-muted rounded-md text-sm break-all">{{ webhookUrl }}</code>
          <Button variant="outline" size="sm" @click="copyWebhookUrl">
            <Copy class="w-4 h-4 mr-1" />
            {{ $t('globals.messages.copy') }}
          </Button>
        </div>
        <p class="text-sm text-muted-foreground">Use this URL to send messages from your website to this inbox.</p>
      </div>
      
      <!-- Webhook Secret (masked) -->
      <div class="space-y-2">
        <label class="text-sm font-semibold text-muted-foreground">{{ $t('admin.inbox.webhookSecret') }}</label>
        <div class="flex gap-2">
          <code class="flex-1 p-3 bg-muted rounded-md text-sm font-mono">
            {{ maskedSecret }}
          </code>
          <Button variant="outline" size="sm" @click="toggleSecretVisibility">
            <Eye v-if="!showSecret" class="w-4 h-4 mr-1" />
            <EyeOff v-else class="w-4 h-4 mr-1" />
            {{ showSecret ? $t('globals.messages.hide') : $t('globals.messages.show') }}
          </Button>
          <Button variant="outline" size="sm" @click="copySecret">
            <Copy class="w-4 h-4 mr-1" />
            {{ $t('globals.messages.copy') }}
          </Button>
        </div>
        <p class="text-sm text-muted-foreground">Secret token used to authenticate webhook requests. Keep this secure.</p>
      </div>
    </div>

    <!-- Email Inbox Details (if applicable) -->
    <div v-if="inbox.channel === 'email' && emailConfig" class="box p-6 space-y-4">
      <h3 class="text-xl font-bold mb-4">{{ $t('globals.terms.email') }} Configuration</h3>
      
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- IMAP Configuration -->
        <div v-if="emailConfig.imap && emailConfig.imap.length > 0" class="space-y-3">
          <h4 class="font-semibold">{{ $t('admin.inbox.imapConfig') }}</h4>
          <div class="space-y-2 text-sm">
            <div>
              <span class="font-medium">{{ $t('globals.terms.host') }}:</span>
              <span class="ml-2">{{ emailConfig.imap[0].host }}</span>
            </div>
            <div>
              <span class="font-medium">{{ $t('globals.terms.port') }}:</span>
              <span class="ml-2">{{ emailConfig.imap[0].port }}</span>
            </div>
            <div>
              <span class="font-medium">{{ $t('admin.inbox.mailbox') }}:</span>
              <span class="ml-2">{{ emailConfig.imap[0].mailbox }}</span>
            </div>
            <div>
              <span class="font-medium">{{ $t('globals.terms.username') }}:</span>
              <span class="ml-2">{{ emailConfig.imap[0].username }}</span>
            </div>
          </div>
        </div>
        
        <!-- SMTP Configuration -->
        <div v-if="emailConfig.smtp && emailConfig.smtp.length > 0" class="space-y-3">
          <h4 class="font-semibold">{{ $t('admin.inbox.smtpConfig') }}</h4>
          <div class="space-y-2 text-sm">
            <div>
              <span class="font-medium">{{ $t('globals.terms.host') }}:</span>
              <span class="ml-2">{{ emailConfig.smtp[0].host }}</span>
            </div>
            <div>
              <span class="font-medium">{{ $t('globals.terms.port') }}:</span>
              <span class="ml-2">{{ emailConfig.smtp[0].port }}</span>
            </div>
            <div>
              <span class="font-medium">{{ $t('globals.terms.username') }}:</span>
              <span class="ml-2">{{ emailConfig.smtp[0].username }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Actions -->
    <div class="flex justify-end gap-2">
      <Button variant="outline" @click="goBack">
        {{ $t('globals.messages.back') }}
      </Button>
      <Button @click="editInbox">
        {{ $t('globals.messages.edit') }}
      </Button>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { format } from 'date-fns'
import { Copy, Eye, EyeOff } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { CustomBreadcrumb } from '@/components/ui/breadcrumb'
import { Spinner } from '@/components/ui/spinner'
import { useI18n } from 'vue-i18n'
import { useEmitter } from '@/composables/useEmitter'
import { EMITTER_EVENTS } from '@/constants/emitterEvents'
import api from '@/api'
import { handleHTTPError } from '@/utils/http'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const emitter = useEmitter()

const isLoading = ref(false)
const inbox = ref({})
const showSecret = ref(false)
const copied = ref(false)

const breadcrumbLinks = computed(() => [
  { path: 'inbox-list', label: t('globals.terms.inbox', 2) },
  { path: '', label: t('globals.messages.view', { name: t('globals.terms.inbox') }) }
])

const emailConfig = computed(() => {
  try {
    if (inbox.value.config && typeof inbox.value.config === 'string') {
      return JSON.parse(inbox.value.config)
    }
    return inbox.value.config || null
  } catch {
    return null
  }
})

const widgetConfig = computed(() => {
  try {
    if (inbox.value.config && typeof inbox.value.config === 'string') {
      return JSON.parse(inbox.value.config)
    }
    return inbox.value.config || {}
  } catch {
    return {}
  }
})

const webhookUrl = computed(() => {
  const baseUrl = window.location.origin
  return `${baseUrl}/api/v1/widget/webhook/${props.id}`
})

const maskedSecret = computed(() => {
  const secret = widgetConfig.value?.webhook_secret || ''
  if (!secret) return '-'
  if (showSecret.value) return secret
  return '•'.repeat(Math.min(secret.length, 32))
})

const formatDate = (date) => {
  if (!date) return '-'
  try {
    return format(new Date(date), 'PPpp')
  } catch {
    return date
  }
}

const copyWebhookUrl = async () => {
  try {
    await navigator.clipboard.writeText(webhookUrl.value)
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
      description: t('globals.messages.copiedToClipboard')
    })
  } catch (error) {
    console.error('Error copying:', error)
  }
}

const copySecret = async () => {
  try {
    const secret = widgetConfig.value?.webhook_secret || ''
    if (secret) {
      await navigator.clipboard.writeText(secret)
      emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
        description: t('globals.messages.copiedToClipboard')
      })
    }
  } catch (error) {
    console.error('Error copying:', error)
  }
}

const toggleSecretVisibility = () => {
  showSecret.value = !showSecret.value
}

const goBack = () => {
  router.push({ name: 'inbox-list' })
}

const editInbox = () => {
  router.push({ name: 'edit-inbox', params: { id: props.id } })
}

const props = defineProps({
  id: {
    type: String,
    required: true
  }
})

onMounted(async () => {
  try {
    isLoading.value = true
    const resp = await api.getInbox(props.id)
    inbox.value = resp.data.data
  } catch (error) {
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
      variant: 'destructive',
      description: handleHTTPError(error).message
    })
    router.push({ name: 'inbox-list' })
  } finally {
    isLoading.value = false
  }
})
</script>

