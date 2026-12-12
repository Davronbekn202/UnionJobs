import { FormEvent, useEffect, useState } from 'react';
import {
  ArrowLeft, Briefcase, Building2, Inbox, List, LogIn, LogOut, MapPin, Phone,
  Plus, Search, Send, Sparkles, Trash2, User, UserPlus, Users, Wrench,
} from 'lucide-react';

type Role = 'worker' | 'employer';
type Me = { id: number; login: string; role: Role; name: string; phone: string; title: string; address: string; about: string; logged_in: boolean };
type Vacancy = { id: number; title: string; salary: string; description: string; experience: string; employer: Me };

const tg = (window as any).Telegram?.WebApp;

async function api<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
  const res = await fetch('/api/v1' + path, {
    method,
    headers: { 'Content-Type': 'application/json', Authorization: 'tma ' + (tg?.initData ?? '') },
    body: body ? JSON.stringify(body) : undefined,
  });
  const data = await res.json().catch(() => null);
  if (!res.ok) throw new Error(data?.error ?? 'Server bilan aloqa yo‘q');
  return data;
}

const initials = (s: string) =>
  s.trim().split(/\s+/).slice(0, 2).map((w) => w[0]?.toUpperCase() ?? '').join('') || '•';

function Form({ fields, initial, button, onSave }: { fields: string[][]; initial?: object; button: string; onSave: (v: any) => Promise<void> }) {
  const [v, setV] = useState<Record<string, string>>({ ...(initial as Record<string, string>) });
  const [msg, setMsg] = useState('');
  const [busy, setBusy] = useState(false);
  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setMsg('');
    try { await onSave(v); setMsg('Saqlandi'); } catch (err) { setMsg((err as Error).message); }
    setBusy(false);
  }
  return (
    <form onSubmit={submit} className="card form">
      {fields.map(([key, label]) => (
        <label key={key} className="field">
          <span>{label}</span>
          {key === 'about' || key === 'description'
            ? <textarea rows={3} maxLength={500} value={v[key] ?? ''} onChange={(e) => setV({ ...v, [key]: e.target.value })} />
            : <input required type={key === 'password' ? 'password' : 'text'} maxLength={key === 'password' ? 72 : 200} value={v[key] ?? ''} onChange={(e) => setV({ ...v, [key]: e.target.value })} />}
        </label>
      ))}
      <button className="btn btn-primary wide" disabled={busy}>{busy ? 'Kuting…' : button}</button>
      {msg && <p role="status" className={`notice ${msg === 'Saqlandi' ? 'ok' : 'err'}`}>{msg}</p>}
    </form>
  );
}

const profileFields = (role: Role) => [
  ['name', 'Ism-familiya'],
  ['phone', 'Telefon'],
  ['title', role === 'worker' ? 'Kasbingiz' : 'Korxona nomi'],
  ['address', role === 'worker' ? 'Shahar yoki tuman' : 'Ish joyi manzili'],
  ['about', role === 'worker' ? 'Tajriba va ko‘nikmalar' : 'Ish joyi haqida'],
];

const CallButton = ({ n }: { n: string }) => (
  <a className="btn btn-ghost" href={`tel:${n}`}><Phone size={16} />{n}</a>
);

const Empty = ({ text }: { text: string }) => (
  <div className="empty"><Inbox size={36} strokeWidth={1.5} /><p>{text}</p></div>
);

export default function App() {
  const [me, setMe] = useState<Me | null>();
  const [role, setRole] = useState<Role>();
  const [screen, setScreen] = useState<'start' | 'login' | 'signup'>('start');
  const [tab, setTab] = useState('vacancies');
  const [vacancies, setVacancies] = useState<Vacancy[]>([]);
  const [workers, setWorkers] = useState<Me[]>([]);
  const [error, setError] = useState('');
  const [q, setQ] = useState('');
  const [region, setRegion] = useState('');
  const [page, setPage] = useState(1);
  const [more, setMore] = useState(false);
  const [notes, setNotes] = useState<Record<number, string>>({});
  const [adding, setAdding] = useState(false);

  const fail = (e: Error) => setError(e.message);
  const loadMe = () => api<Me | null>('/me').then(setMe).catch(fail);
  const load = () => {
    setError('');
    if (tab === 'profile') return;
    const params = new URLSearchParams({ q, region, page: String(page), mine: tab === 'mine' ? '1' : '' });
    api<{ items: any[]; has_more: boolean }>(`/${tab === 'workers' ? 'workers' : 'vacancies'}?${params}`)
      .then((d) => { (tab === 'workers' ? setWorkers : setVacancies)(d.items); setMore(d.has_more); })
      .catch(fail);
  };
  const open = (id: string) => { setTab(id); setPage(1); setQ(''); setRegion(''); setAdding(false); setVacancies([]); setWorkers([]); setMore(false); };
  const apply = (id: number) => api(`/vacancies/${id}/apply`, 'POST')
    .then(() => 'Ariza yuborildi').catch((e: Error) => e.message)
    .then((m) => setNotes((n) => ({ ...n, [id]: m })));

  useEffect(() => { tg?.ready(); tg?.expand(); loadMe(); }, []);
  useEffect(() => { if (me) load(); }, [tab, me?.login, q, region, page]);

  const save = async (v: Me) => setMe(await api<Me>('/me', 'PUT', v));
  const enter = async (path: string, v: object) => {
    const user = await api<Me>(path, 'POST', v);
    setMe(user); setNotes({});
    open('vacancies');
  };
  const logout = () => api('/logout', 'POST').then(() => {
    setMe(null); setScreen('start'); setRole(undefined);
    setVacancies([]); setWorkers([]); setAdding(false); setError('');
  }).catch(fail);
  const back = () => (role ? setRole(undefined) : setScreen('start'));

  if (me === undefined) return (
    <div className="center"><div className="spinner" /><p>{error || 'Yuklanmoqda…'}</p></div>
  );

  if (!me) return (
    <div className="app auth">
      <section className="hero">
        <div className="logo-lg"><Sparkles size={28} /></div>
        <h1>UnionJobs</h1>
        <p>Ishchi ish topadi, ish beruvchi xodim topadi.</p>
      </section>

      {screen !== 'start' && <button className="btn btn-ghost back" onClick={back}><ArrowLeft size={16} />Orqaga</button>}

      {screen === 'start' && (
        <div className="stack">
          <button className="btn btn-primary wide" onClick={() => setScreen('login')}><LogIn size={18} />Kirish</button>
          <button className="btn btn-ghost wide" onClick={() => setScreen('signup')}><UserPlus size={18} />Ro‘yxatdan o‘tish</button>
        </div>
      )}

      {screen === 'login' && <Form key="login" fields={[['login', 'Login'], ['password', 'Parol']]} button="Kirish" onSave={(v) => enter('/login', v)} />}

      {screen === 'signup' && (!role ? (
        <div className="roles">
          <button className="role-card worker" onClick={() => setRole('worker')}>
            <Wrench size={26} /><b>Ish qidiryapman</b><span>Profil yarating va vakansiyalarni ko‘ring</span>
          </button>
          <button className="role-card employer" onClick={() => setRole('employer')}>
            <Briefcase size={26} /><b>Xodim qidiryapman</b><span>Vakansiya oching va ishchilarni toping</span>
          </button>
        </div>
      ) : (
        <div data-role={role} className="stack">
          {role === 'worker' && <p className="notice">Profilingiz va telefoningiz ish beruvchilarga ko‘rinadi.</p>}
          <Form key={role} fields={[...profileFields(role), ['login', 'Login (kamida 3 belgi)'], ['password', 'Parol (kamida 6 belgi)']]}
            button="Ro‘yxatdan o‘tish" onSave={(v) => enter('/register', { ...v, role })} />
        </div>
      ))}
    </div>
  );

  const boss = me.role === 'employer';
  const tabs = [
    { id: 'vacancies', label: 'Vakansiyalar', Icon: Briefcase },
    ...(boss ? [{ id: 'workers', label: 'Nomzodlar', Icon: Users }, { id: 'mine', label: 'E’lonlarim', Icon: List }] : []),
    { id: 'profile', label: 'Profil', Icon: User },
  ];
  const current = tabs.find((t) => t.id === tab);

  return (
    <div className="app" data-role={me.role}>
      <header className="topbar">
        <div className="who">
          <div className="avatar">{initials(me.name || me.login)}</div>
          <div>
            <b>{current?.label}</b>
            <span>{me.name}</span>
          </div>
        </div>
        <span className="role-chip">{boss ? <Building2 size={14} /> : <Wrench size={14} />}{boss ? 'Ish beruvchi' : 'Ishchi'}</span>
      </header>

      <main>
        {error && <p role="alert" className="notice err">{error}</p>}

        {(tab === 'vacancies' || tab === 'workers') && (
          <div className="filters">
            <label className="search">
              <Search size={16} />
              <input type="search" placeholder="Lavozim yoki kasb" value={q} onChange={(e) => { setQ(e.target.value); setPage(1); }} />
            </label>
            <label className="search">
              <MapPin size={16} />
              <input type="search" placeholder="Hudud" value={region} onChange={(e) => { setRegion(e.target.value); setPage(1); }} />
            </label>
          </div>
        )}

        {(tab === 'vacancies' || tab === 'mine') && <>
          {tab === 'mine' && (
            <button className="btn btn-primary wide" onClick={() => setAdding(!adding)}>
              <Plus size={18} />{adding ? 'Yopish' : 'Yangi vakansiya ochish'}
            </button>
          )}
          {adding && (
            <Form button="E’lon qilish"
              fields={[['title', 'Lavozim'], ['salary', 'Maosh'], ['experience', 'Kerakli tajriba'], ['description', 'Talablar va ish vaqti']]}
              onSave={async (v) => { await api('/vacancies', 'POST', v); setAdding(false); load(); }} />
          )}
          {!vacancies.length && <Empty text={tab === 'mine' ? 'Siz hali vakansiya ochmagansiz' : 'Hozircha vakansiya yo‘q'} />}
          {vacancies.map((v, i) => (
            <article key={v.id} className="card job" style={{ animationDelay: `${i * 40}ms` }}>
              <div className="job-head">
                <div className="avatar">{initials(v.employer.title || v.employer.name)}</div>
                <div className="grow">
                  <h2>{v.title}</h2>
                  <p className="meta"><Building2 size={14} />{v.employer.title}</p>
                </div>
                {v.salary && <span className="salary">{v.salary}</span>}
              </div>
              <div className="chips">
                <span className="chip"><MapPin size={14} />{v.employer.address}</span>
                <span className="chip"><Wrench size={14} />{v.experience || 'Tajriba shart emas'}</span>
              </div>
              {v.description && <p className="desc">{v.description}</p>}
              <div className="actions">
                {tab === 'mine' ? (
                  <button className="btn btn-danger" onClick={() => api(`/vacancies/${v.id}`, 'DELETE').then(load).catch(fail)}>
                    <Trash2 size={16} />O‘chirish
                  </button>
                ) : (
                  <>
                    {!boss && (
                      <button className="btn btn-primary grow" onClick={() => apply(v.id)}>
                        <Send size={16} />{notes[v.id] ?? 'Ariza topshirish'}
                      </button>
                    )}
                    <CallButton n={v.employer.phone} />
                  </>
                )}
              </div>
            </article>
          ))}
        </>}

        {tab === 'workers' && <>
          {!workers.length && <Empty text="Nomzod topilmadi" />}
          {workers.map((w, i) => (
            <article key={w.id} className="card job" style={{ animationDelay: `${i * 40}ms` }}>
              <div className="job-head">
                <div className="avatar">{initials(w.name)}</div>
                <div className="grow">
                  <h2>{w.name}</h2>
                  <p className="meta"><Wrench size={14} />{w.title}</p>
                </div>
              </div>
              <div className="chips"><span className="chip"><MapPin size={14} />{w.address}</span></div>
              {w.about && <p className="desc">{w.about}</p>}
              <div className="actions"><CallButton n={w.phone} /></div>
            </article>
          ))}
        </>}

        {tab !== 'profile' && (page > 1 || more) && (
          <div className="pager">
            <button className="btn btn-ghost" disabled={page === 1} onClick={() => setPage(page - 1)}>← Oldingi</button>
            <span>{page}-sahifa</span>
            <button className="btn btn-ghost" disabled={!more} onClick={() => setPage(page + 1)}>Keyingi →</button>
          </div>
        )}

        {tab === 'profile' && <>
          <section className="card profile-head">
            <div className="avatar big">{initials(me.name || me.login)}</div>
            <div>
              <h2>{me.name}</h2>
              <p className="meta">Login: {me.login}</p>
            </div>
          </section>
          <Form initial={me} fields={profileFields(me.role)} button="O‘zgarishlarni saqlash" onSave={save} />
          <button className="btn btn-ghost wide" onClick={logout}><LogOut size={16} />Chiqish</button>
        </>}
      </main>

      <nav className="tabbar">
        {tabs.map(({ id, label, Icon }) => (
          <button key={id} aria-current={tab === id} onClick={() => open(id)}>
            <Icon size={20} strokeWidth={tab === id ? 2.4 : 2} />
            <span>{label}</span>
          </button>
        ))}
      </nav>
    </div>
  );
}
