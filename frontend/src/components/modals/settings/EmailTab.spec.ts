/**
 * Email Digest Feature - End-to-End Frontend Tests
 *
 * These tests verify the complete functionality of the email settings UI.
 */

import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest';
import { mount, VueWrapper } from '@vue/test-utils';
import { createPinia, setActivePinia } from 'pinia';
import EmailTab from './EmailTab.vue';
import { useI18n } from 'vue-i18n';
import en from '@/i18n/locales/en';
import zh from '@/i18n/locales/zh';

// Mock fetch API
global.fetch = vi.fn();

describe('EmailTab Component', () => {
  let wrapper: VueWrapper;
  let pinia: ReturnType<typeof createPinia>;

  beforeEach(() => {
    pinia = createPinia();
    setActivePinia(pinia);

    // Default successful config fetch
    (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValue({
      ok: true,
      json: async () => ({
        email_enabled: 'false',
        email_provider: 'smtp',
        email_address: '',
        email_schedule_time: '09:00',
        smtp_host: '',
        smtp_port: '587',
        smtp_username: '',
        smtp_password: '',
        resend_api_key: '',
        resend_from_email: '',
      }),
    });
  });

  afterEach(() => {
    if (wrapper) {
      wrapper.unmount();
    }
    vi.clearAllMocks();
  });

  describe('UI Rendering', () => {
    it('should render email settings interface', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      // Check main elements exist
      expect(wrapper.find('input[type="checkbox"]').exists()).toBe(true);
      expect(wrapper.find('select').exists()).toBe(true);
      expect(wrapper.find('input[type="time"]').exists()).toBe(true);
    });

    it('should show email configuration when enabled', async () => {
      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValue({
        ok: true,
        json: async () => ({
          email_enabled: 'true',
          email_provider: 'smtp',
          email_address: 'test@example.com',
          email_schedule_time: '09:00',
          smtp_host: 'smtp.example.com',
          smtp_port: '587',
          smtp_username: 'user@example.com',
          smtp_password: 'secret',
          resend_api_key: '',
          resend_from_email: '',
        }),
      });

      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();
      await wrapper.vm.$nextTick(); // Wait for fetch

      // Check SMTP fields are visible when provider is SMTP
      expect(wrapper.text()).toContain('SMTP');
    });

    it('should show Resend settings when Resend provider is selected', async () => {
      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValue({
        ok: true,
        json: async () => ({
          email_enabled: 'true',
          email_provider: 'resend',
          email_address: 'test@example.com',
          email_schedule_time: '09:00',
          smtp_host: '',
          smtp_port: '',
          smtp_username: '',
          smtp_password: '',
          resend_api_key: 're_test_key',
          resend_from_email: 'noreply@example.com',
        }),
      });

      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();
      await wrapper.vm.$nextTick();

      // Check Resend fields are visible
      expect(wrapper.text()).toContain('Resend');
    });
  });

  describe('Enable/Disable Toggle', () => {
    it('should toggle email digest enable state', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      const checkbox = wrapper.find('input[type="checkbox"]');
      expect(checkbox.element.checked).toBe(false);

      // Mock successful save
      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValue({
        ok: true,
        json: async () => ({}),
      });

      await checkbox.setChecked(true);
      await wrapper.vm.$nextTick();

      expect(checkbox.element.checked).toBe(true);
    });
  });

  describe('Provider Switching', () => {
    it('should switch from SMTP to Resend', async () => {
      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValue({
        ok: true,
        json: async () => ({
          email_enabled: 'true',
          email_provider: 'smtp',
          email_address: 'test@example.com',
          email_schedule_time: '09:00',
          smtp_host: 'smtp.example.com',
          smtp_port: '587',
          smtp_username: 'user@example.com',
          smtp_password: 'secret',
          resend_api_key: '',
          resend_from_email: '',
        }),
      });

      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();
      await wrapper.vm.$nextTick();

      // Mock save response
      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValue({
        ok: true,
        json: async () => ({}),
      });

      const select = wrapper.find('select');
      await select.setValue('resend');
      await wrapper.vm.$nextTick();

      expect(wrapper.vm.form.email_provider).toBe('resend');
    });
  });

  describe('Form Validation', () => {
    it('should require recipient email when enabled', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      // Enable email without setting recipient
      wrapper.vm.form.email_enabled = true;
      wrapper.vm.form.email_address = '';

      await wrapper.vm.saveConfig();

      // Should have validation error
      expect(wrapper.vm.errors.email_address).toBeTruthy();
    });

    it('should validate email format', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      wrapper.vm.form.email_enabled = true;
      wrapper.vm.form.email_address = 'invalid-email';

      await wrapper.vm.saveConfig();

      // Should have format error
      expect(wrapper.vm.errors.email_address).toBeTruthy();
    });

    it('should require SMTP host when SMTP provider selected', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      wrapper.vm.form.email_enabled = true;
      wrapper.vm.form.email_provider = 'smtp';
      wrapper.vm.form.email_address = 'test@example.com';
      wrapper.vm.form.smtp_host = '';

      await wrapper.vm.saveConfig();

      expect(wrapper.vm.errors.smtp_host).toBeTruthy();
    });

    it('should require Resend API key when Resend provider selected', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      wrapper.vm.form.email_enabled = true;
      wrapper.vm.form.email_provider = 'resend';
      wrapper.vm.form.email_address = 'test@example.com';
      wrapper.vm.form.resend_api_key = '';

      await wrapper.vm.saveConfig();

      expect(wrapper.vm.errors.resend_api_key).toBeTruthy();
    });
  });

  describe('Test Email Sending', () => {
    it('should send test email successfully', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      // Mock successful test
      (global.fetch as ReturnType<typeof vi.fn>)
        .mockResolvedValueOnce({
          ok: true,
          json: async () => ({}),
        })
        .mockResolvedValueOnce({
          ok: true,
          json: async () => ({
            success: true,
            message: 'Test email sent successfully',
          }),
        });

      // Enable email and configure
      wrapper.vm.form.email_enabled = true;
      wrapper.vm.form.email_provider = 'smtp';
      wrapper.vm.form.email_address = 'test@example.com';
      wrapper.vm.form.smtp_host = 'smtp.example.com';
      wrapper.vm.form.smtp_port = '587';

      await wrapper.vm.sendTestEmail();

      await wrapper.vm.$nextTick();
      await wrapper.vm.$nextTick();

      // Should show success message
      expect(wrapper.vm.testResult?.type).toBe('success');
    });

    it('should show loading state while sending test email', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      // Create pending promise for fetch
      let resolveFetch: (value: any) => void;
      const fetchPromise = new Promise((resolve) => {
        resolveFetch = resolve;
      });

      (global.fetch as ReturnType<typeof vi.fn>).mockReturnValue(fetchPromise);

      wrapper.vm.form.email_enabled = true;
      wrapper.vm.form.email_provider = 'smtp';
      wrapper.vm.form.email_address = 'test@example.com';
      wrapper.vm.form.smtp_host = 'smtp.example.com';
      wrapper.vm.form.smtp_port = '587';

      const sendPromise = wrapper.vm.sendTestEmail();

      await wrapper.vm.$nextTick();

      // Should be loading
      expect(wrapper.vm.isTesting).toBe(true);

      resolveFetch({ ok: true, json: async () => ({ success: true }) });
      await sendPromise;
    });

    it('should handle test email error gracefully', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      // Mock successful save but failed test
      (global.fetch as ReturnType<typeof vi.fn>)
        .mockResolvedValueOnce({
          ok: true,
          json: async () => ({}),
        })
        .mockResolvedValueOnce({
          ok: false,
          status: 500,
        });

      wrapper.vm.form.email_enabled = true;
      wrapper.vm.form.email_provider = 'smtp';
      wrapper.vm.form.email_address = 'test@example.com';
      wrapper.vm.form.smtp_host = 'smtp.example.com';
      wrapper.vm.form.smtp_port = '587';

      await wrapper.vm.sendTestEmail();

      await wrapper.vm.$nextTick();
      await wrapper.vm.$nextTick();

      // Should show error message
      expect(wrapper.vm.testResult?.type).toBe('error');
    });
  });

  describe('Settings Persistence', () => {
    it('should load configuration on mount', async () => {
      const expectedConfig = {
        email_enabled: 'true',
        email_provider: 'smtp',
        email_address: 'user@example.com',
        email_schedule_time: '08:30',
        smtp_host: 'smtp.gmail.com',
        smtp_port: '587',
        smtp_username: 'sender@gmail.com',
        smtp_password: 'password123',
        resend_api_key: '',
        resend_from_email: '',
      };

      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValue({
        ok: true,
        json: async () => expectedConfig,
      });

      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();
      await wrapper.vm.$nextTick();

      expect(wrapper.vm.form.email_enabled).toBe(true);
      expect(wrapper.vm.form.email_provider).toBe('smtp');
      expect(wrapper.vm.form.email_address).toBe('user@example.com');
      expect(wrapper.vm.form.email_schedule_time).toBe('08:30');
      expect(wrapper.vm.form.smtp_host).toBe('smtp.gmail.com');
    });
  });

  describe('i18n Translations', () => {
    it('should display English labels', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      const text = wrapper.text();

      expect(text).toContain('Email Settings');
      expect(text).toContain('Enable Email Digest');
      expect(text).toContain('Email Provider');
      expect(text).toContain('SMTP');
      expect(text).toContain('Resend');
    });

    it('should update provider options correctly', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      const options = wrapper.vm.providerOptions;
      expect(options).toHaveLength(2);
      expect(options[0].value).toBe('smtp');
      expect(options[0].label).toBe('SMTP');
      expect(options[1].value).toBe('resend');
      expect(options[1].label).toBe('Resend');
    });
  });

  describe('Form Computed Properties', () => {
    it('should be valid when email is disabled', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      wrapper.vm.form.email_enabled = false;

      expect(wrapper.vm.isFormValid).toBe(true);
    });

    it('should be valid when email enabled with SMTP configured', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      wrapper.vm.form.email_enabled = true;
      wrapper.vm.form.email_address = 'test@example.com';
      wrapper.vm.form.email_provider = 'smtp';
      wrapper.vm.form.smtp_host = 'smtp.example.com';
      wrapper.vm.form.smtp_port = '587';

      expect(wrapper.vm.isFormValid).toBe(true);
    });

    it('should be valid when email enabled with Resend configured', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      wrapper.vm.form.email_enabled = true;
      wrapper.vm.form.email_address = 'test@example.com';
      wrapper.vm.form.email_provider = 'resend';
      wrapper.vm.form.resend_api_key = 're_test_key';
      wrapper.vm.form.resend_from_email = 'noreply@example.com';

      expect(wrapper.vm.isFormValid).toBe(true);
    });

    it('should be invalid when email enabled without recipient', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      wrapper.vm.form.email_enabled = true;
      wrapper.vm.form.email_address = '';

      expect(wrapper.vm.isFormValid).toBe(false);
    });

    it('should be invalid when SMTP selected without host', async () => {
      wrapper = mount(EmailTab, {
        global: {
          plugins: [pinia],
        },
      });

      await wrapper.vm.$nextTick();

      wrapper.vm.form.email_enabled = true;
      wrapper.vm.form.email_address = 'test@example.com';
      wrapper.vm.form.email_provider = 'smtp';
      wrapper.vm.form.smtp_host = '';

      expect(wrapper.vm.isFormValid).toBe(false);
    });
  });
});
