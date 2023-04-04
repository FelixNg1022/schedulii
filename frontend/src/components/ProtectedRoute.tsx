import type { ReactElement } from "react";
import { Navigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import type AuthProviderPropsType from "../context/AuthProviderPropsType";

const ProtectedRoute = ({ children }: AuthProviderPropsType): ReactElement => {
    const appContext = useAuth();

    if (!appContext?.token && process.env.NODE_ENV != "development") {
        return <Navigate to={"/"} replace />;
    } else {
        return <> {children} </>;
    }
};

export default ProtectedRoute;
