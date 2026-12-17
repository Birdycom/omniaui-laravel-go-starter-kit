import { Form, Head } from '@inertiajs/react';
import InputError from '@/components/input-error';
import PasswordInput from '@/components/password-input';
import TextLink from '@/components/text-link';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { register } from '@/routes';
import { store } from '@/routes/login';
import { request } from '@/routes/password';

type Props = {
    status?: string;
    canResetPassword: boolean;
    demo?: { email: string; password: string } | null;
};

export default function Login({ status, canResetPassword, demo }: Props) {
    return (
        <>
            <Head title="Log in" />

            <Form {...store.form()} resetOnSuccess={['password']} className="gap-1.5 flex flex-col">
                {({ processing, errors }) => (
                    <>
                        <div className="gap-1.5 grid">
                            <div className="gap-0.5 grid">
                                <Label htmlFor="email">Email address</Label>
                                <Input
                                    id="email"
                                    type="email"
                                    name="email"
                                    required
                                    autoFocus
                                    autoComplete="email"
                                    placeholder="email@example.com"
                                    defaultValue={demo?.email}
                                    aria-invalid={errors.email ? true : undefined}
                                    aria-describedby={errors.email ? 'email-error' : undefined}
                                />
                                <InputError id="email-error" message={errors.email} />
                            </div>

                            <div className="gap-0.5 grid">
                                <div className="align-items-center flex">
                                    <Label htmlFor="password">Password</Label>
                                    {canResetPassword && (
                                        <TextLink href={request()} className="font-0.8 ml-auto">
                                            Forgot your password?
                                        </TextLink>
                                    )}
                                </div>
                                <PasswordInput
                                    id="password"
                                    name="password"
                                    required
                                    autoComplete="current-password"
                                    placeholder="Password"
                                    defaultValue={demo?.password}
                                    aria-invalid={errors.password ? true : undefined}
                                    aria-describedby={errors.password ? 'password-error' : undefined}
                                />
                                <InputError id="password-error" message={errors.password} />
                            </div>

                            <div className="align-items-center space-x-0.7 flex">
                                <Checkbox id="remember" name="remember" />
                                <Label htmlFor="remember">Remember me</Label>
                            </div>

                            <Button
                                type="submit"
                                className="mt-1 w-full"
                                disabled={processing}
                                data-test="login-button"
                            >
                                {processing && <Spinner />}
                                Log in
                            </Button>
                        </div>

                        <div className="font-0.8 app-fg-muted text-center">
                            Don't have an account? <TextLink href={register()}>Sign up</TextLink>
                        </div>
                    </>
                )}
            </Form>

            {status && <div className="mb-1 font-0.8 font-medium text-green-30 text-center">{status}</div>}
        </>
    );
}

Login.layout = {
    title: 'Log in to your account',
    description: 'Enter your email and password below to log in',
};
