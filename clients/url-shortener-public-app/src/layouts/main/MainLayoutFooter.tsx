export default function MainLayoutFooter() {
  return (
    <footer className="mt-20 py-10 border-t border-slate-100 text-center text-slate-400 text-sm">
      <p>&copy; {new Date().getUTCFullYear()} Url Shortener</p>
    </footer>
  )
}