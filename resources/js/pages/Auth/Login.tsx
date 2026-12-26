import { Form, Link } from '@inertiajs/react';

import Field from '../../components/Field';
import GuestLayout from '../../layouts/GuestLayout';

export default function Login() {
    return (
        <GuestLayout title="Entre para enviar e acompanhar seus vídeos">
            <Form action="/login" method="post" className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field
                            label="E-mail"
                            name="email"
                            type="email"
                            autoComplete="email"
                            required
                            error={errors.email}
                        />
                        <Field
                            label="Senha"
                            name="password"
                            type="password"
                            autoComplete="current-password"
                            required
                            error={errors.password}
                        />
                        <label className="flex items-center gap-2 text-sm text-slate-600">
                            <input type="checkbox" name="remember" value="true" /> Lembrar de mim
                        </label>
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-rose-600 px-4 py-2 font-medium text-white hover:bg-rose-700 disabled:opacity-50"
                        >
                            Entrar
                        </button>
                        <p className="text-center text-sm text-slate-500">
                            Ainda não tem conta?{' '}
                            <Link href="/register" className="font-medium text-rose-600">
                                Cadastre-se
                            </Link>
                        </p>
                    </>
                )}
            </Form>
        </GuestLayout>
    );
}
