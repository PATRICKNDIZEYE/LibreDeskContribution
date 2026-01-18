<template>
  <div class="p-6 space-y-6">
    <PageHeader title="Organizations" description="Create and manage tenant workspaces." />

    <Card class="box">
      <CardHeader>
        <CardTitle>Create Organization</CardTitle>
        <CardDescription>Use a short name and optional slug. Slug defaults to name.</CardDescription>
      </CardHeader>
      <CardContent>
        <div v-if="!canManageOrganizations" class="text-sm text-destructive">
          SuperAdmin access is required to manage organizations.
        </div>
        <form v-else class="grid gap-4 md:grid-cols-2" @submit.prevent="createOrganization">
          <div class="space-y-2">
            <Label for="org-name">Name</Label>
            <Input id="org-name" v-model.trim="newOrg.name" placeholder="Acme Support" />
          </div>
          <div class="space-y-2">
            <Label for="org-slug">Slug</Label>
            <Input id="org-slug" v-model.trim="newOrg.slug" placeholder="acme-support" />
          </div>
          <div class="space-y-2">
            <Label for="admin-first-name">Admin first name</Label>
            <Input
              id="admin-first-name"
              v-model.trim="newOrg.admin_first_name"
              placeholder="Ava"
            />
          </div>
          <div class="space-y-2">
            <Label for="admin-last-name">Admin last name</Label>
            <Input
              id="admin-last-name"
              v-model.trim="newOrg.admin_last_name"
              placeholder="Stone"
            />
          </div>
          <div class="space-y-2">
            <Label for="admin-email">Admin email</Label>
            <Input id="admin-email" v-model.trim="newOrg.admin_email" placeholder="admin@acme.io" />
          </div>
          <div class="space-y-2">
            <Label for="admin-password">Admin password</Label>
            <Input
              id="admin-password"
              v-model.trim="newOrg.admin_password"
              placeholder="Strong password"
              type="password"
            />
          </div>
          <div class="md:col-span-2">
            <Button type="submit" :is-loading="isCreating" :disabled="isCreating">
              Create organization
            </Button>
          </div>
        </form>
      </CardContent>
    </Card>

    <Card class="box">
      <CardHeader>
        <CardTitle>Organizations</CardTitle>
        <CardDescription>All organizations in this instance.</CardDescription>
      </CardHeader>
      <CardContent>
        <div v-if="isLoading" class="text-sm text-muted-foreground">Loading organizations...</div>
        <div v-else-if="organizations.length === 0" class="text-sm text-muted-foreground">
          No organizations yet.
        </div>
        <Table v-else>
          <TableHeader>
            <TableRow>
              <TableHead>Name</TableHead>
              <TableHead>Slug</TableHead>
              <TableHead class="text-right">Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="org in organizations" :key="org.id">
              <TableCell>
                <Input
                  v-if="editingId === org.id"
                  v-model.trim="editForm.name"
                  class="max-w-xs"
                />
                <span v-else class="font-medium">{{ org.name }}</span>
              </TableCell>
              <TableCell>
                <Input
                  v-if="editingId === org.id"
                  v-model.trim="editForm.slug"
                  class="max-w-xs"
                />
                <span v-else class="text-sm text-muted-foreground">{{ org.slug }}</span>
              </TableCell>
              <TableCell class="text-right">
                <div class="flex justify-end gap-2">
                  <Button
                    v-if="editingId === org.id"
                    size="sm"
                    :is-loading="isSaving"
                    :disabled="isSaving"
                    @click="saveOrganization(org.id)"
                  >
                    Save
                  </Button>
                  <Button
                    v-if="editingId === org.id"
                    size="sm"
                    variant="secondary"
                    @click="cancelEdit"
                  >
                    Cancel
                  </Button>
                  <Button v-else size="sm" variant="outline" @click="startEdit(org)">
                    Edit
                  </Button>
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </CardContent>
    </Card>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useEmitter } from '@/composables/useEmitter'
import { EMITTER_EVENTS } from '@/constants/emitterEvents'
import { handleHTTPError } from '@/utils/http'
import { useUserStore } from '@/stores/user'
import { permissions } from '@/constants/permissions'
import api from '@/api'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import PageHeader from '@/components/layout/PageHeader.vue'

const userStore = useUserStore()
const emitter = useEmitter()

const organizations = ref([])
const isLoading = ref(false)
const isCreating = ref(false)
const isSaving = ref(false)
const editingId = ref(null)
const newOrg = ref({
  name: '',
  slug: '',
  admin_first_name: '',
  admin_last_name: '',
  admin_email: '',
  admin_password: ''
})
const editForm = ref({ name: '', slug: '' })

const canManageOrganizations = computed(() => {
  return (
    userStore.email?.toLowerCase() === 'system' ||
    userStore.can(permissions.ORGANIZATIONS_MANAGE)
  )
})

const fetchOrganizations = async () => {
  if (!canManageOrganizations.value) return
  isLoading.value = true
  try {
    const resp = await api.getOrganizations()
    organizations.value = resp.data.data || []
  } catch (error) {
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
      variant: 'destructive',
      description: handleHTTPError(error).message
    })
  } finally {
    isLoading.value = false
  }
}

const createOrganization = async () => {
  if (!newOrg.value.name.trim()) {
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
      variant: 'destructive',
      description: 'Name is required.'
    })
    return
  }
  if (!newOrg.value.admin_first_name.trim() || !newOrg.value.admin_email.trim() || !newOrg.value.admin_password.trim()) {
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
      variant: 'destructive',
      description: 'Admin first name, email, and password are required.'
    })
    return
  }
  isCreating.value = true
  try {
    const resp = await api.createOrganization({
      name: newOrg.value.name,
      slug: newOrg.value.slug,
      admin_first_name: newOrg.value.admin_first_name,
      admin_last_name: newOrg.value.admin_last_name,
      admin_email: newOrg.value.admin_email,
      admin_password: newOrg.value.admin_password
    })
    organizations.value = [resp.data.data, ...organizations.value]
    newOrg.value = {
      name: '',
      slug: '',
      admin_first_name: '',
      admin_last_name: '',
      admin_email: '',
      admin_password: ''
    }
  } catch (error) {
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
      variant: 'destructive',
      description: handleHTTPError(error).message
    })
  } finally {
    isCreating.value = false
  }
}

const startEdit = (org) => {
  editingId.value = org.id
  editForm.value = { name: org.name, slug: org.slug }
}

const cancelEdit = () => {
  editingId.value = null
  editForm.value = { name: '', slug: '' }
}

const saveOrganization = async (id) => {
  if (!editForm.value.name.trim()) {
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
      variant: 'destructive',
      description: 'Name is required.'
    })
    return
  }
  isSaving.value = true
  try {
    const resp = await api.updateOrganization(id, {
      name: editForm.value.name,
      slug: editForm.value.slug
    })
    const index = organizations.value.findIndex((org) => org.id === id)
    if (index >= 0) {
      organizations.value[index] = resp.data.data
    }
    cancelEdit()
  } catch (error) {
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
      variant: 'destructive',
      description: handleHTTPError(error).message
    })
  } finally {
    isSaving.value = false
  }
}

onMounted(fetchOrganizations)
</script>
