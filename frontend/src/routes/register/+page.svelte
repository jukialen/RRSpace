<script lang="ts">
    let name = $state('');
    let email = $state('');
    let password = $state('');
    let role = $state('client'); // client | owner
    let error = $state('');
    let showPass = $state(true);
	 // let isSSO = $state(false);
    // let animateSSO = $state(false);

	let emailInput: HTMLInputElement;
	let passwordInput: HTMLInputElement;

	const changePassVisibility = () => (showPass = !showPass);

	// const toggleSSO = () => {
	// 	animateSSO = true;
	// 	isSSO = !isSSO;
	// };

    async function handleRegister() {
        try {
            await axios.post('/api/auth/register', { name, email, password, role });
            window.location.href = '/login';
        } catch (e) {
            error = 'Błąd rejestracji. Sprawdź dane.';
        }
    }

   	$effect(() => {
		if (form?.errors?.email) {
			emailInput?.focus();
		} else if (form?.errors?.password) {
			passwordInput?.focus();
		}
	});
</script>

<div class="card">
    <h2>Rejestracja</h2>
    {#if error}<p class="error">{error}</p>{/if}
    <form on:submit|preventDefault={handleRegister}>
        <label>
            Imię
            <input type="text" bind:value={name} required />
        </label>
        <label>
            Email
            <input type="email" bind:value={email} required />
        </label>
        <label>
            Hasło
            <input type="password" bind:value={password} required />
        </label>
        <label>
            Rola
            <select bind:value={role}>
                <option value="client">Klient</option>
                <option value="owner">Właściciel studia</option>
            </select>
        </label>
        <button type="submit" class="btn btn-primary">Zarejestruj</button>
    </form>
    <p><a href="/login">Masz już konto? Zaloguj</a></p>
</div>

<section class={styles.signup}>
	<div class={styles.container}>
		<div class={styles.desktopView}>
			<div class={styles.title}>
				<img src={Logo} class={styles.logo} alt="logo" />
				<h1>{m.form_title_create()}</h1>
			</div>
			<form method="POST" class={styles.form} use:enhance novalidate>
				<input
					type="email"
					placeholder={m.form_email()}
					name="email"
					bind:value={email}
					class={form?.errors.email ? styles.input__error : ''}
					bind:this={emailInput}
				/>
				{#if !!form?.errors?.email}
					<p class={styles.error}>{form?.errors.email}</p>
				{/if}
				<div class={styles.passContainer}>
					<input
						type={showPass ? 'password' : 'text'}
						placeholder={m.form_password()}
						name="password"
						bind:value={password}
						class={form?.errors.password ? styles.input__error : ''}
						bind:this={passwordInput}
					/>

					<button class={styles.passIcon} onclick={changePassVisibility}>
						{#if showPass}
							<ShowPass />
						{:else}
							<HidePass />
						{/if}
					</button>
				</div>
				{#if !!form?.errors?.password}
					<p class={styles.error}>{form.errors.password}</p>
				{/if}

				{#if !!form?.success}
					<Toast message={form?.message} />
				{/if}

				<button class={styles.createButton} type="submit">
					{m.form_signup()}
				</button>
			</form>

			<p class={styles.moreFromOption}>{m.NavForm_or()}</p>

			<!-- <Providers
				appleTranslate={m.NavFrom_createViaApple()}
				googleTranslate={m.NavFrom_createViaGoogle()}
				kakaoTranslate={m.NavFrom_createViaKakao()}
				notionTranslate={m.NavFrom_createViaNotion()}
				linkedInTranslate={m.NavFrom_createViaLinkedIn()}
				ssoTranslate={m.NavFrom_createViaSSO()}
				moreOptsTranslate={m.NavForm_providerTitleMoreRegistration()}
				{supabase}
				{form}
				{isSSO}
				{animateSSO}
				{toggleSSO}
			/> -->

			<p class={styles.infoRegistration}>
				{m.NavForm_acceptInfoOne()}
				<a href="/terms">{m.NavForm_acceptInfoTwo()}</a>
				{m.NavForm_acceptInfoThree()}
				<a href="/privacy">{m.NavForm_acceptInfoFour()}</a>{m.NavForm_dot()}
			</p>

			<section class={styles.loginSection}>
				<span>{m.NavForm_changeToCreate()}</span>
				<button onclick={() => goto('/signin')}>{m.form_signin()}</button>
			</section>
		</div>
		<img src={data.avatar.image} class={styles.imgForDesktop} alt={data.avatar.imageAlt} />
	</div>
</section>
