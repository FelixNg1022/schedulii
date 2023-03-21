import type { Dispatch, SetStateAction } from "react";

type AppContextDataType = {
    token: string | null;

    setToken: Dispatch<SetStateAction<string | null>>;
    onLogin: () => void;
    onLogout: () => void;
};

export default AppContextDataType;
