import { fail } from '@sveltejs/kit';
import * as Yup from 'yup';
import type { Actions, PageServerLoad } from './$types';
import { m } from '#lib/paraglide/messages';

import { mappingCookieToImg } from '#lib/config/avvatar/common';
import { SchemaValidation } from '#lib/helpers/schemaValidation/schemaValidation';
import { backendUrl } from '#lib/helpers/paths.ts';

import type { AvatarKindsType } from 'myTypes/avatar.types';
import { SignAvatarsStepLast } from '#lib/config/avvatar/signInUp';

export const load: PageServerLoad = async ({ cookies, parent, depends }) => {
	// To sprawi, że invalidate('supabase:auth') zadziała na tej stronie
	depends('backend:auth');

	const data = await parent(); // Inherits the user from the layout

	const selectedAvatar = (cookies.get('avatar') || 'default') as AvatarKindsType;
	const num = mappingCookieToImg(selectedAvatar);

	return { ...data, avatar: SignAvatarsStepLast[num] };
};
export const actions = {
	default: async ({ request }) => {
		try {
   const formData = await request.formData();
			const name = formData.get('name') as string;
			const email = formData.get('email') as string;
			const password = formData.get('password') as string;

   const schemaValidation = Yup.object({
    name: SchemaValidation().username,
				email: SchemaValidation().email,
				password: SchemaValidation().password
			});
			const valiResult = await schemaValidation.validate({ name, email, password }, { abortEarly: false });

			const res = await fetch(`${backendUrl}/auth/login`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ name: valiResult.name, email: valiResult.email, password: valiResult.password })
			});

			const { Error, Message } = await res.json().catch(() => null);


			if (Error || Message) {
				if (
					Message.includes('User already registered') ||
					Message.includes('User already exists') ||
					Message === 'Email not confirmed'
				) {
					return fail(400, {
						errors: { email: '', password: '' },
						message: m.NavForm_theSameEmail(),
						success: false
					});
				} else {
					return fail(400, {
						errors: { email: '', password: '' },
						message: m.form_communication_server_error(),
						success: false
					});
				}
			}

			if (user?.id) {
				console.log('!user?.confirmation_sent_at', !user?.confirmation_sent_at);
				return !user?.confirmation_sent_at
					? fail(400, {
							errors: { email: '', password: '' },
							message: m.NavForm_unVerified(),
							success: false
						})
					: {
							errors: { email: '', password: '' },
							success: true,
							message: m.NavForm_successInfoRegistration()
						};
			} else {
				return fail(400, {
					errors: { email: '', password: '' },
					message: m.form_communication_server_error(),
					success: false
				});
			}
		} catch (e) {
			if (e instanceof Yup.ValidationError) {
				const errors: Record<string, string> = {};

				e.inner.forEach((err) => {
					if (err.path && !errors[err.path]) {
						errors[err.path] = err.message;
					}
				});
				return fail(400, { errors, message: '', success: false });
			}

			return fail(500, {
				errors: { email: '', password: '' },
				message: m.form_communication_server_error(),
				success: false
			});
		}
	}
} satisfies Actions;
