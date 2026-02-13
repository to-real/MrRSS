<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue';
import { useI18n } from 'vue-i18n';
import {
  PhEnvelope,
  PhEnvelopeSimple,
  PhCheck,
  PhX,
  PhClock,
  PhUser,
  PhKey,
  PhPlugs,
  PhPaperPlaneTilt,
  PhGear,
} from '@phosphor-icons/vue';
import { SettingGroup, SettingItem, SubSettingItem, NestedSettingsContainer, TipBox, InputControl } from '@/components/settings';
import '@/components/settings/styles.css';

const { t } = useI18n();

// Email configuration interface
interface EmailConfig {
  email_enabled: boolean;
  email_provider: 'smtp' | 'resend';
  email_address: string;
  email_schedule_time: string;
  smtp_host: string;
  smtp_port: string;
  smtp_username: string;
  smtp_password: string;
  resend_api_key: string;
  resend_from_email: string;
}

// Local form state
const form = reactive<EmailConfig>({
  email_enabled: false,
  email_provider: 'smtp',
  email_address: '',
  email_schedule_time: '09:00',
  smtp_host: '',
  smtp_port: '587',
  smtp_username: '',
  smtp_password: '',
  resend_api_key: '',
  resend_from_email: '',
});

// UI state
const isLoading = ref(true);
const isSaving = ref(false);
const isTesting = ref(false);
const testResult = ref<{ type: 'success' | 'error'; message: string } | null>(null);

// Validation errors
const errors = reactive<Record<string, string>>({});

// Provider options
const providerOptions = [
  { value: 'smtp', label: 'SMTP' },
  { value: 'resend', label: 'Resend' },
];

// Load email configuration
async function loadConfig() {
  isLoading.value = true;
  try {
    const response = await fetch('/api/email/config');
    if (response.ok) {
      const config = await response.json();
      // Update form with loaded values
      Object.assign(form, {
        email_enabled: config.email_enabled === 'true' || config.email_enabled === true,
        email_provider: config.email_provider || 'smtp',
        email_address: config.email_address || '',
        email_schedule_time: config.email_schedule_time || '09:00',
        smtp_host: config.smtp_host || '',
        smtp_port: config.smtp_port || '587',
        smtp_username: config.smtp_username || '',
        smtp_password: config.smtp_password || '',
        resend_api_key: config.resend_api_key || '',
        resend_from_email: config.resend_from_email || '',
      });
    }
  } catch (error) {
    console.error('Failed to load email config:', error);
  } finally {
    isLoading.value = false;
  }
}

// Save email configuration
async function saveConfig() {
  // Clear previous errors
  Object.keys(errors).forEach((key) => delete errors[key]);

  // Validate required fields
  if (form.email_enabled) {
    if (!form.email_address?.trim()) {
      errors.email_address = t('setting.email.recipientEmail') + ' is required';
    }
    if (!isValidEmail(form.email_address)) {
      errors.email_address = t('setting.email.invalidEmail');
    }
    if (form.email_provider === 'smtp') {
      if (!form.smtp_host?.trim()) {
        errors.smtp_host = t('setting.email.smtpHost') + ' is required';
      }
      if (!form.smtp_port?.trim()) {
        errors.smtp_port = t('setting.email.smtpPort') + ' is required';
      }
    }
    if (form.email_provider === 'resend') {
      if (!form.resend_api_key?.trim()) {
        errors.resend_api_key = t('setting.email.resendApiKey') + ' is required';
      }
      if (!form.resend_from_email?.trim()) {
        errors.resend_from_email = t('setting.email.resendFromEmail') + ' is required';
      } else if (!isValidEmail(form.resend_from_email)) {
        errors.resend_from_email = t('setting.email.invalidEmail');
      }
    }
  }

  // If there are errors, don't save
  if (Object.keys(errors).length > 0) {
    return;
  }

  isSaving.value = true;
  try {
    const payload = {
      email_enabled: form.email_enabled ? 'true' : 'false',
      email_provider: form.email_provider,
      email_address: form.email_address,
      email_schedule_time: form.email_schedule_time,
      smtp_host: form.smtp_host,
      smtp_port: form.smtp_port,
      smtp_username: form.smtp_username,
      smtp_password: form.smtp_password,
      resend_api_key: form.resend_api_key,
      resend_from_email: form.resend_from_email,
    };

    const response = await fetch('/api/email/config', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });

    if (response.ok) {
      // Emit update event (even though this tab doesn't use SettingsData directly)
      testResult.value = { type: 'success', message: t('setting.email.settingsSaved') };
      setTimeout(() => (testResult.value = null), 3000);
    } else {
      throw new Error('Failed to save');
    }
  } catch (error) {
    console.error('Failed to save email config:', error);
    testResult.value = { type: 'error', message: t('setting.email.saveFailed') };
  } finally {
    isSaving.value = false;
  }
}

// Send test email
async function sendTestEmail() {
  // First save the config
  await saveConfig();

  // If there were errors during save, don't proceed
  if (Object.keys(errors).length > 0) {
    return;
  }

  isTesting.value = true;
  testResult.value = null;

  try {
    const response = await fetch('/api/email/test', {
      method: 'POST',
    });

    const result = await response.json();

    if (result.success) {
      testResult.value = { type: 'success', message: t('setting.email.testSuccess') };
    } else {
      testResult.value = {
        type: 'error',
        message: result.message || t('setting.email.testError'),
      };
    }
  } catch (error) {
    console.error('Failed to send test email:', error);
    testResult.value = { type: 'error', message: t('setting.email.testError') };
  } finally {
    isTesting.value = false;
    // Clear result after 5 seconds
    setTimeout(() => (testResult.value = null), 5000);
  }
}

// Email validation helper
function isValidEmail(email: string): boolean {
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  return emailRegex.test(email);
}

// Computed property to check if form is valid
const isFormValid = computed(() => {
  if (!form.email_enabled) return true;
  if (!form.email_address?.trim()) return false;
  if (!isValidEmail(form.email_address)) return false;
  if (form.email_provider === 'smtp') {
    if (!form.smtp_host?.trim()) return false;
    if (!form.smtp_port?.trim()) return false;
  }
  if (form.email_provider === 'resend') {
    if (!form.resend_api_key?.trim()) return false;
    if (!form.resend_from_email?.trim()) return false;
    if (!isValidEmail(form.resend_from_email)) return false;
  }
  return true;
});

// Load config on mount
onMounted(() => {
  loadConfig();
});

// Handle blur to validate and save
function handleBlur() {
  saveConfig();
}
</script>

<template>
  <div class="space-y-4 sm:space-y-6">
    <!-- Enable Email Digest -->
    <SettingGroup :icon="PhEnvelope" :title="t('setting.email.emailSettings')">
      <div class="setting-item">
        <div class="flex-1 flex items-center sm:items-start gap-2 sm:gap-3 min-w-0">
          <PhEnvelopeSimple :size="20" class="text-text-secondary mt-0.5 shrink-0 sm:w-6 sm:h-6" />
          <div class="flex-1 min-w-0">
            <div class="font-medium mb-0 sm:mb-1 text-sm sm:text-base">
              {{ t('setting.email.enableEmailDigest') }}
            </div>
            <div class="text-xs text-text-secondary hidden sm:block">
              {{ t('setting.email.enableEmailDigestDesc') }}
            </div>
          </div>
        </div>
        <input
          v-model="form.email_enabled"
          type="checkbox"
          class="toggle"
          :disabled="isLoading || isSaving"
          @change="saveConfig"
        />
      </div>
    </SettingGroup>

    <!-- Email Configuration (shown when enabled) -->
    <NestedSettingsContainer v-if="form.email_enabled">
      <!-- Email Provider -->
      <SubSettingItem
        :icon="PhGear"
        :title="t('setting.email.emailProvider')"
        :description="t('setting.email.emailProviderDesc')"
      >
        <select
          v-model="form.email_provider"
          class="input-field w-28 sm:w-32 text-xs sm:text-sm"
          :disabled="isLoading"
          @change="saveConfig"
        >
          <option v-for="option in providerOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </select>
      </SubSettingItem>

      <!-- Recipient Email -->
      <SubSettingItem
        :icon="PhEnvelope"
        :title="t('setting.email.recipientEmail')"
        :description="t('setting.email.recipientEmailDesc')"
        required
      >
        <InputControl
          v-model="form.email_address"
          type="email"
          :placeholder="user@example.com"
          :error="errors.email_address"
          width="lg"
          :disabled="isLoading || isSaving"
          @blur="handleBlur"
        />
      </SubSettingItem>

      <!-- Schedule Time -->
      <SubSettingItem
        :icon="PhClock"
        :title="t('setting.email.sendTime')"
        :description="t('setting.email.sendTimeDesc')"
      >
        <input
          v-model="form.email_schedule_time"
          type="time"
          class="input-field w-24 sm:w-28 text-xs sm:text-sm"
          :disabled="isLoading || isSaving"
          @blur="handleBlur"
        />
      </SubSettingItem>

      <!-- SMTP Settings -->
      <SettingGroup
        v-if="form.email_provider === 'smtp'"
        :icon="PhPlugs"
        :title="t('setting.email.smtpSettings')"
        :description="t('setting.email.smtpSettingsDesc')"
      >
        <!-- SMTP Host -->
        <SubSettingItem
          :icon="PhGear"
          :title="t('setting.email.smtpHost')"
          :description="t('setting.email.smtpHostDesc')"
          required
        >
          <InputControl
            v-model="form.smtp_host"
            :placeholder="smtp.example.com"
            :error="errors.smtp_host"
            width="md"
            :disabled="isLoading || isSaving"
            @blur="handleBlur"
          />
        </SubSettingItem>

        <!-- SMTP Port -->
        <SubSettingItem
          :icon="PhPlugs"
          :title="t('setting.email.smtpPort')"
          :description="t('setting.email.smtpPortDesc')"
          required
        >
          <InputControl
            v-model="form.smtp_port"
            :placeholder="'587'"
            :error="errors.smtp_port"
            width="sm"
            class="text-center"
            :disabled="isLoading || isSaving"
            @blur="handleBlur"
          />
        </SubSettingItem>

        <!-- SMTP Username -->
        <SubSettingItem
          :icon="PhUser"
          :title="t('setting.email.username')"
          :description="t('setting.email.smtpUsernameDesc')"
        >
          <InputControl
            v-model="form.smtp_username"
            :placeholder="user@example.com"
            width="md"
            :disabled="isLoading || isSaving"
            @blur="handleBlur"
          />
        </SubSettingItem>

        <!-- SMTP Password -->
        <SubSettingItem
          :icon="PhKey"
          :title="t('setting.email.password')"
          :description="t('setting.email.smtpPasswordDesc')"
        >
          <InputControl
            v-model="form.smtp_password"
            type="password"
            :placeholder="•••••••••"
            width="md"
            :disabled="isLoading || isSaving"
            @blur="handleBlur"
          />
        </SubSettingItem>
      </SettingGroup>

      <!-- Resend Settings -->
      <SettingGroup
        v-if="form.email_provider === 'resend'"
        :icon="PhPaperPlaneTilt"
        :title="t('setting.email.resendSettings')"
        :description="t('setting.email.resendSettingsDesc')"
      >
        <!-- Resend API Key -->
        <SubSettingItem
          :icon="PhKey"
          :title="t('setting.email.resendApiKey')"
          :description="t('setting.email.resendApiKeyDesc')"
          required
        >
          <InputControl
            v-model="form.resend_api_key"
            type="password"
            :placeholder="'re_xxxxxxxxxxxx'"
            :error="errors.resend_api_key"
            width="lg"
            :disabled="isLoading || isSaving"
            @blur="handleBlur"
          />
        </SubSettingItem>

        <!-- Resend From Email -->
        <SubSettingItem
          :icon="PhEnvelope"
          :title="t('setting.email.resendFromEmail')"
          :description="t('setting.email.resendFromEmailDesc')"
          required
        >
          <InputControl
            v-model="form.resend_from_email"
            type="email"
            :placeholder="'noreply@example.com'"
            :error="errors.resend_from_email"
            width="lg"
            :disabled="isLoading || isSaving"
            @blur="handleBlur"
          />
        </SubSettingItem>
      </SettingGroup>

      <!-- Test Email Button & Result -->
      <div class="flex items-center gap-3 mt-4">
        <button
          class="btn-primary"
          :disabled="isTesting || isSaving || !isFormValid"
          @click="sendTestEmail"
        >
          <PhPaperPlaneTilt v-if="!isTesting" :size="16" />
          <span>{{ isTesting ? t('setting.email.sending') : t('setting.email.sendTestEmail') }}</span>
        </button>

        <!-- Test Result Display -->
        <Transition
          enter-active-class="transition-opacity duration-200"
          leave-active-class="transition-opacity duration-200"
          enter-from-class="opacity-0"
          leave-to-class="opacity-0"
        >
          <div
            v-if="testResult"
            class="flex items-center gap-2 px-3 py-1.5 rounded-md text-sm"
            :class="{
              'bg-green-500/10 text-green-600 dark:text-green-400': testResult.type === 'success',
              'bg-red-500/10 text-red-600 dark:text-red-400': testResult.type === 'error',
            }"
          >
            <PhCheck v-if="testResult.type === 'success'" :size="16" />
            <PhX v-else :size="16" />
            <span>{{ testResult.message }}</span>
          </div>
        </Transition>
      </div>

      <!-- Tip about configuration -->
      <TipBox type="tip" :title="t('setting.email.configTip')">
        {{ t('setting.email.configTipDesc') }}
      </TipBox>
    </NestedSettingsContainer>
  </div>
</template>

<style scoped>
@reference "../../../../style.css";

.toggle {
  @apply w-10 h-5 appearance-none bg-bg-tertiary rounded-full relative cursor-pointer border border-border transition-colors checked:bg-accent checked:border-accent shrink-0;
}

.toggle::after {
  content: '';
  @apply absolute top-0.5 left-0.5 w-3.5 h-3.5 bg-white rounded-full shadow-sm transition-transform;
}

.toggle:checked::after {
  transform: translateX(20px);
}

.input-field {
  @apply p-1.5 sm:p-2.5 border border-border rounded-md bg-bg-secondary text-text-primary focus:border-accent focus:outline-none transition-colors text-xs sm:text-sm;
}

.input-field:disabled {
  @apply cursor-not-allowed opacity-50;
}

.btn-primary {
  @apply bg-accent text-white border-none px-4 py-2 rounded-md cursor-pointer font-medium hover:bg-accent-hover transition-colors flex items-center gap-2 shrink-0;
}

.btn-primary:disabled {
  @apply opacity-50 cursor-not-allowed;
}
</style>
