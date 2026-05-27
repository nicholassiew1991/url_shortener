import UrlForm from "../../components/home/UrlForm";

export default function Home() {
  return (
    <>
      <div className="text-center mb-12">
        <h1 className="text-4xl md:text-6xl font-extrabold text-slate-900 mb-6 tracking-tight">
          Url Shortener
        </h1>
      </div>
      <UrlForm />
    </>
  )
}