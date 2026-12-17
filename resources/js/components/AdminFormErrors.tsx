export default function AdminFormErrors({ errors }: { errors: Record<string, string> }) {
    const messages = [
        ...new Set(Object.values(errors).filter((value) => typeof value === 'string' && value.length > 0)),
    ];
    if (!messages.length) return null;
    return (
        <div className="form-alert" role="alert">
            {messages.map((message) => (
                <p key={message}>{message}</p>
            ))}
        </div>
    );
}
