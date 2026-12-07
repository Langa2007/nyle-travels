'use client';

import { useEffect, useRef } from 'react';
import toast from 'react-hot-toast';
import { useAuth } from '@/context/AuthContext';

const GOOGLE_CLIENT_ID =
  process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID ||
  '766373716111-naoh8vma3on54nnhtlolhr2orae6q14v.apps.googleusercontent.com';

export default function GoogleIdentitySync({
  text = 'continue_with',
  context = 'signin',
  onSuccess,
  onError,
  className = '',
}) {
  const { loginWithGoogle } = useAuth();
  const buttonRef = useRef(null);
  const onSuccessRef = useRef(onSuccess);
  const onErrorRef = useRef(onError);
  const loginWithGoogleRef = useRef(loginWithGoogle);

  useEffect(() => {
    onSuccessRef.current = onSuccess;
    onErrorRef.current = onError;
    loginWithGoogleRef.current = loginWithGoogle;
  }, [loginWithGoogle, onError, onSuccess]);

  useEffect(() => {
    if (typeof window === 'undefined' || !buttonRef.current) return;

    let disposed = false;
    let retryTimer;
    let attempts = 0;

    const handleCredentialResponse = async (response) => {
      try {
        if (!response?.credential) {
          throw new Error('Google did not return a sign-in credential.');
        }
        const user = await loginWithGoogleRef.current(response.credential);

        if (onSuccessRef.current) {
          await onSuccessRef.current(user);
        } else {
          window.location.replace('/');
        }
      } catch (error) {
        console.error('[Nyle Travel] Google popup sign-in error:', error);
        const message = error.response?.data?.message || error.message || 'Google sign-in failed. Please try again.';
        if (onErrorRef.current) {
          onErrorRef.current(message);
        } else {
          toast.error(message);
        }
      }
    };

    const initializeButton = () => {
      if (disposed) return;
      if (!window.google?.accounts?.id) {
        if (attempts++ < 50) {
          retryTimer = window.setTimeout(initializeButton, 100);
        } else {
          const message = 'Google sign-in is unavailable. Please try again later.';
          if (onErrorRef.current) {
            onErrorRef.current(message);
          } else {
            toast.error(message);
          }
        }
        return;
      }

      buttonRef.current.innerHTML = '';
      window.google.accounts.id.initialize({
        client_id: GOOGLE_CLIENT_ID,
        callback: handleCredentialResponse,
        auto_select: false,
        use_fedcm_for_prompt: false,
        cancel_on_tap_outside: true,
        context,
      });

      window.google.accounts.id.renderButton(buttonRef.current, {
        type: 'standard',
        theme: 'outline',
        size: 'large',
        text,
        shape: 'pill',
        logo_alignment: 'left',
        width: buttonRef.current.offsetWidth || 320,
      });
    };

    initializeButton();

    return () => {
      disposed = true;
      window.clearTimeout(retryTimer);
      if (buttonRef.current) {
        buttonRef.current.innerHTML = '';
      }
    };
  }, [context, text]);

  return <div ref={buttonRef} className={className} />;
}
