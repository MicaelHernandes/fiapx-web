import { Form, Link } from '@inertiajs/react';

import Field from '../../components/Field';
import GuestLayout from '../../layouts/GuestLayout';

export default function Register() {
    return (
        <GuestLayout title="Crie sua conta">
            <Form action="/register" method="post" className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="Nome" name="name" autoComplete="name" required error={errors.name} />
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
                            autoComplete="new-password"
                            required
                            error={errors.password}
                        />
                        <Field
                            label="Confirme a senha"
                            name="password_confirmation"
                            type="password"
                            autoComplete="new-password"
                            required
                        />
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-rose-600 px-4 py-2 font-medium text-white hover:bg-rose-700 disabled:opacity-50"
                        >
                            Cadastrar
                        </button>
                        <p className="text-center text-sm text-slate-500">
                            Já tem conta?{' '}
                            <Link href="/login" className="font-medium text-rose-600">
                                Entrar
                            </Link>
                        </p>
                    </>
                )}
            </Form>
        </GuestLayout>
    );
}
